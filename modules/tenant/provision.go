package tenant

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	utils2 "github.com/x-thooh/thooh-admin/app/core/utils"
	apptenant "github.com/x-thooh/thooh-admin/pkg/tenant"
)

// Provision 给一个租户开好「能用」的最小环境：根组织、岗位、参与者、超管用户、
// 超级管理员角色，以及超管的全量接口授权。
//
// 三条硬要求（saas-rollout.md §13.4）：
//  1. 幂等：重复开户不产生重复角色/组织。判据是「这个租户已经有 admin 用户」。
//  2. 单事务：半开完的租户比开不出来的更难查。
//  3. 可审计：开户动作由调用方写 mon_oper_log（带 tenant_id）。
//
// 为什么用裸 SQL 而不是各模块的 model：modules/tenant 一旦 import modules/sys/user、
// modules/sys/role，就触发 LAY002（模块之间不许引对方本体），而这条断言是钉住的。
func Provision(ctx context.Context, t CtlTenant) error {
	ctx = apptenant.WithContext(ctx, t.Code)
	db := apptenant.DB(ctx)

	// 幂等判据放在事务外先查一次：这个租户已经开过就什么都不做。
	//
	// tenant_id 必须**显式**写进条件：用 db.Table("sys_user") 时 Statement.Schema 是 nil，
	// 租户回调判不出该不该加条件，于是这个 count 数的是全库的 admin——默认租户里就有一个，
	// 于是每一次开户都在这里提前 return nil，一行都没开出去。
	// 回调不是万能的：拿不到 schema 的地方必须自己写租户条件。
	var n int64
	if err := db.Raw("select count(*) from sys_user where tenant_id = ? and username = ?",
		t.Code, "admin").Scan(&n).Error; err != nil {
		return fmt.Errorf("开户前查 %q 的 admin 失败：%w", t.Code, err)
	}
	if n > 0 {
		return nil
	}

	// 初始口令：与「导入用户」同一条口径——读 sys_config 的 sys.user.initPassword，
	// 读不到就 123456。不在这里发明第二个默认值。
	initPwd := "123456"
	var cfgPwd string
	if err := db.Raw("select keval from sys_config where tenant_id = ? and kenam = ?",
		t.Code, "sys.user.initPassword").Scan(&cfgPwd).Error; err == nil && cfgPwd != "" {
		initPwd = cfgPwd
	}
	pwdHash, hashErr := utils2.PasswordHash(initPwd)
	if hashErr != nil {
		return fmt.Errorf("开户 %q：初始口令散列失败：%w", t.Code, hashErr)
	}

	return db.Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		orgId := "org-" + t.Code
		postId := "post-" + t.Code
		actorId := "act-" + t.Code
		userId := "u-" + t.Code
		roleId := now.UnixNano() / 1000

		steps := []struct {
			what string
			sql  string
			args []any
		}{
			{"根组织", "INSERT INTO sys_org (id,name,pid,tier,avtag,crtim,tenant_id) VALUES (?,?,?,?,?,?,?)",
				[]any{orgId, t.Name, "", "_" + orgId + "_", 1, now, t.Code}},
			{"默认岗位", "INSERT INTO sys_post (id,name,orgid,tier,avtag,crtim,tenant_id) VALUES (?,?,?,?,?,?,?)",
				[]any{postId, "默认岗位", orgId, "_" + orgId + "_", 1, now, t.Code}},
			{"参与者", "INSERT INTO sys_actor (id,name,type,tenant_id) VALUES (?,?,?,?)",
				[]any{actorId, "管理员", 1, t.Code}},
			// 超管必须带一个能用的口令散列：不带的话开户「成功」，但这个租户谁
			// 都登不进去——PasswordVerify("", hash) 永远 false。
			{"超管用户", "INSERT INTO sys_user (id,username,name,orgid,avtag,password,crtim,tenant_id) VALUES (?,?,?,?,?,?,?,?)",
				[]any{userId, "admin", "管理员", orgId, 1, pwdHash, now, t.Code}},
			{"超级管理员角色", "INSERT INTO sys_role (id,name,scope,type,avtag,crtim,tenant_id) VALUES (?,?,?,?,?,?,?)",
				[]any{roleId, "超级管理员", "1", 1, 1, now, t.Code}},
			{"角色绑参与者", "INSERT INTO sys_role_actor (rid,aid,tenant_id) VALUES (?,?,?)",
				[]any{roleId, actorId, t.Code}},
			{"岗位绑参与者", "INSERT INTO sys_post_actor (pid,aid,tenant_id) VALUES (?,?,?)",
				[]any{postId, actorId, t.Code}},
		}
		for _, s := range steps {
			if err := tx.Exec(s.sql, s.args...).Error; err != nil {
				return fmt.Errorf("开户 %q：%s 失败：%w", t.Code, s.what, err)
			}
		}

		// 超管全量授权：sys_api 是平台资产（D-42），跨租户读它是对的；写回 sys_role_api 时带租户
		if err := tx.Exec(
			"INSERT INTO sys_role_api (rid,aid,tenant_id) SELECT ?, id, ? FROM sys_api", roleId, t.Code,
		).Error; err != nil {
			return fmt.Errorf("开户 %q：超管授权失败：%w", t.Code, err)
		}

		// 把本租户的超管登记到控制面（T-68 的判据来源）。
		//
		// 不写这一步的后果：IsTenantOwner 读 ctl_tenant.owner_id，新租户里它是 NULL，
		// 于是这个租户的 admin 在系统眼里**不是超管**——删用户、改角色、看全部数据
		// 这些「只有超管能做」的操作全部被拒，而现象是「开户成功但什么都干不了」。
		if err := tx.Exec(
			"UPDATE ctl_tenant SET owner_id = ? WHERE code = ?", userId, t.Code,
		).Error; err != nil {
			return fmt.Errorf("开户 %q：登记超管失败：%w", t.Code, err)
		}
		return nil
	})
}
