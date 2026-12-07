package tenant

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/x-thooh/thooh-admin/app/core/utils/R"
	"github.com/x-thooh/thooh-admin/common/r"
	apptenant "github.com/x-thooh/thooh-admin/pkg/tenant"
)

// List 列出控制面里的租户。这张表是平台资产：平台运营看全部租户，租户自己看不到别人的行。
//
// 这里用 Platform() 而不是 DB(ctx)：ctl_tenant 没有 tenant_id 列，
// 按租户限定反而查不到任何行。
func List(c *gin.Context) {
	var rows []CtlTenant
	if err := apptenant.Platform().Order("crtim").Find(&rows).Error; err != nil {
		R.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, r.Ok(rows))
}

type CreateBo struct {
	Code      string `json:"code" binding:"required"`
	Name      string `json:"name" binding:"required"`
	Isolation string `json:"isolation"`
	Dsn       string `json:"dsn"` // 仅 db 策略必填：那个库的连接串不归本进程管
}

// Create 开户：写一行 ctl_tenant，然后把这个租户的最小环境种出来。
//
// 幂等性由 Provision 保证（已有 admin 用户就跳过），所以重复调这个接口不会造出
// 第二套角色与组织——两次调用都返回成功，但数据只有一份。
func Create(c *gin.Context) {
	var bo CreateBo
	if err := c.ShouldBind(&bo); err != nil {
		R.FailParam(c, fmt.Errorf("参数不能为空"))
		return
	}
	// 租户码会进 schema 策略的 DSN（库名），也会进各表的 tenant_id。
	// 校验只做在 FromRequest 的话，`acme?allowAllFiles=true` 这类码能直接改连接参数。
	//
	// 用 NormalizeCode 而不是 ValidCode：要存进去的是**归一化之后**的那一份。
	// 存原始值会让「库里是 ACME、请求头归一化成 acme」永远匹配不上。
	code, ok := apptenant.NormalizeCode(bo.Code)
	if !ok {
		R.FailParam(c, fmt.Errorf("租户码 %q 不合法：只允许小写字母、数字与短横线，最长 %d 位", bo.Code, apptenant.MaxLen))
		return
	}
	bo.Code = code
	switch bo.Isolation {
	case "":
		bo.Isolation = IsolationRow
	case IsolationRow, IsolationSchema:
	case IsolationDB:
		if bo.Dsn == "" {
			R.FailParam(c, fmt.Errorf("db 策略要 dsn：那个库在别的实例上，本进程建不出来"))
			return
		}
	default:
		R.FailParam(c, fmt.Errorf("隔离策略 %q 不在闭集里：%s / %s / %s", bo.Isolation, IsolationRow, IsolationSchema, IsolationDB))
		return
	}

	ctx := c.Request.Context()
	t := CtlTenant{Code: bo.Code, Name: bo.Name, Isolation: bo.Isolation, Dsn: bo.Dsn, Status: StatusActive}

	if bo.Isolation == IsolationRow {
		// row：控制面行与租户数据同库，一个事务盖住两者。
		err := apptenant.Platform().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := tx.Create(&t).Error; err != nil {
				return err
			}
			return ProvisionTx(tx, ctx, t)
		})
		if err != nil {
			R.FailErr(c, err)
			return
		}
		c.JSON(http.StatusOK, r.Ok(t))
		return
	}

	// schema / db：租户数据在另一个库，MySQL 的事务跳不了库，没有「一次成或一次不成」。
	// 所以先把数据那边的事全做完（建库、验证已迁移），最后才写控制面行：
	// 早一步写，失败就多一条 status=active 但什么都干不了的租户。
	if bo.Isolation == IsolationSchema {
		if err := createSchemaDatabase(ctx, bo.Code); err != nil {
			R.FailErr(c, err)
			return
		}
	}
	if err := ensureTenantReady(ctx, bo.Code); err != nil {
		R.FailParam(c, fmt.Errorf("租户库 %q 还没就绪（%v）：先跑 make migrate-tenant TENANT=%s 建表，再开户", bo.Code, err, bo.Code))
		return
	}
	if err := apptenant.Platform().WithContext(ctx).Create(&t).Error; err != nil {
		R.FailErr(c, err)
		return
	}
	if err := Provision(ctx, t); err != nil {
		// 跨库没有事务，只能把刚写的控制面行拿掉——不拿掉就是半开户。
		_ = apptenant.Platform().WithContext(ctx).Delete(&CtlTenant{}, "code = ?", bo.Code).Error
		R.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, r.Ok(t))
}

// createSchemaDatabase 给 schema 策略建库。库名就是租户码——与 pkg/tenant 里拼 DSN
// 的口径同源，写两遍值迟早会漂，所以两边都从 CtlTenant.Code 取。
//
// 只在 schema 策略下调：db 策略的库在别的实例上，这里建不出来；row 策略不需要。
func createSchemaDatabase(ctx context.Context, code string) error {
	// 库名是标识符，不能走占位符。code 已过 ValidCode（只允许 [a-z0-9-]），
	// 而 ValidCode 就是这道注入防线的全部理由——没有它，这里就是拼接点。
	sql := fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci", code)
	if err := apptenant.Platform().WithContext(ctx).Exec(sql).Error; err != nil {
		return fmt.Errorf("建租户库 %q 失败：%w", code, err)
	}
	return nil
}

// ensureTenantReady 确认租户库里已经有表。
//
// 为什么开户前要验：schema/db 策略下 Provision 会连到租户库写数据，而那个库是空的
// （从没跑过迁移）时，报的是一句 `Error 1146 Table 'x.sys_org' doesn't exist`——
// 看得出错在哪，看不出该做什么。验一次，把「先跑 make migrate-tenant」写进错误里。
func ensureTenantReady(ctx context.Context, code string) error {
	db, err := apptenant.ForTenant(ctx, code)
	if err != nil {
		return err
	}
	var n int64
	if err := db.Raw("select count(*) from information_schema.tables where table_schema = database() and table_name = 'sys_user'").Scan(&n).Error; err != nil {
		return fmt.Errorf("查租户库的表失败：%w", err)
	}
	if n == 0 {
		return fmt.Errorf("库里没有 sys_user")
	}
	return nil
}
