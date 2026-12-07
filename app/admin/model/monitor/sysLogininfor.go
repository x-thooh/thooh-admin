package monitor

import (
	"context"
	"time"

	"github.com/x-thooh/thooh-admin/app/admin/model/system"
	"github.com/x-thooh/thooh-admin/app/admin/model/tools"
	utils2 "github.com/x-thooh/thooh-admin/app/core/utils"
	"github.com/x-thooh/thooh-admin/app/core/utils/R"
	"github.com/x-thooh/thooh-admin/pkg/tenant"

	useragent "github.com/wenlng/go-user-agent"
)

// SysLogininfor model：数据库字段
type SysLogininfor struct {
	TenantId      string    `json:"tenantId" gorm:"column:tenant_id;default:default"` //租户码（见 pkg/tenant）
	InfoId        int       `json:"infoId" gorm:"column:id;primaryKey"`               //表示主键
	UserName      string    `json:"userName" gorm:"column:username"`
	Ipaddr        string    `json:"ipaddr" gorm:"column:loip"`
	LoginLocation string    `json:"loginLocation" gorm:"column:loloc"`
	Browser       string    `json:"browser" gorm:"column:browser"`
	Os            string    `json:"os" gorm:"column:os"`
	Status        string    `json:"status" gorm:"column:sutag"`
	Msg           string    `json:"msg" gorm:"column:himsg"`
	LoginTime     time.Time `json:"loginTime" gorm:"column:lotim;type:datetime"`
}

// TableName 指定数据库表名称
func (SysLogininfor) TableName() string {
	return "mon_login_log"
}

// 分页查询
func SelectLogininforList(ctx context.Context, params tools.SearchTableDataParam) ([]SysLogininfor, int64) {
	var pageNum = params.PageNum
	var pageSize = params.PageSize
	sysLogininfo := params.Other.(SysLogininfor)
	var ipaddr = sysLogininfo.Ipaddr
	var userName = sysLogininfo.UserName
	var status = sysLogininfo.Status

	var orderByColumn = params.OrderByColumn
	var isAsc = params.IsAsc

	var beginTime = params.Params.BeginTime
	var endTime = params.Params.EndTime

	var total int64
	db := tenant.DB(ctx).Model(SysLogininfor{})

	if ipaddr != "" {
		db.Where("loip like ?", ipaddr+"%")
	}
	if status != "" {
		db.Where("sutag = ?", status)
	}
	if userName != "" {
		db.Where("username like ?", userName+"%")
	}
	if beginTime != "" {
		//Loc, _ := time.LoadLocation("Asia/Shanghai")
		//startTime1, _ := time.ParseInLocation(constants.DateFormat, beginTime, Loc)
		//endTime = endTime + " 23:59:59"
		//endTime1, _ := time.ParseInLocation(constants.TimeFormat, endTime, Loc)
		startTime1, endTime1 := utils2.GetBeginAndEndTime(beginTime, endTime)
		//db.Where("lotim >= ? and lotim <= ?", startTime1, endTime1)
		db.Where("lotim >= ?", startTime1)
		db.Where("lotim <= ?", endTime1)
	}
	if orderByColumn != "" {
		if "ascending" == isAsc {
			if "loginTime" == orderByColumn {
				db.Order("lotim DESC")
			}
			if "userName" == orderByColumn {
				db.Order("username DESC")
			}
		}
		if "descending" == isAsc {
			if "loginTime" == orderByColumn {
				db.Order("lotim ASC")
			}
			if "userName" == orderByColumn {
				db.Order("username ASC")
			}
		}
	}
	if err := db.Count(&total).Error; err != nil {
		return nil, 0
	}
	offset := (pageNum - 1) * pageSize
	var list []SysLogininfor
	db.Order("id DESC").Offset(offset).Limit(pageSize).Find(&list)
	return list, total
}

// ClientMeta 是登录日志需要的请求事实：ip 与 User-Agent 由 api 层取好再传进来。
// 持久化层不收 *gin.Context——框架对象一进 model，分层就作废（LAY001）。
type ClientMeta struct {
	Ip        string
	UserAgent string
}

func LoginInfoAdd(ctx context.Context, meta ClientMeta, param system.LoginParam, message string, loginSucess bool) R.Result {
	var status = "0"
	if loginSucess {
		status = "0"
	} else {
		status = "1"
	}
	Os := useragent.GetOsName(meta.UserAgent)
	browser := useragent.GetBrowserName(meta.UserAgent)
	var info = SysLogininfor{
		UserName:      param.UserName,
		Msg:           message,
		Ipaddr:        meta.Ip,
		LoginLocation: "" + utils2.GetRealAddressByIP(meta.Ip),
		Browser:       "" + browser,
		Os:            "" + Os,
		Status:        status,
		LoginTime:     time.Now(),
	}
	if info.InfoId == 0 {
		info.InfoId = int(utils2.NextIntId())
	}
	if err := tenant.DB(ctx).Model(SysLogininfor{}).Create(&info).First(&SysLogininfor{}).Error; err != nil {
		return R.FailResult(err)
	}
	return R.ReturnSuccess("操作成功")
}

func DelectLoginlog(ctx context.Context, operIds []int) R.Result {
	if err := tenant.DB(ctx).Model(&SysLogininfor{}).Delete("id in (?)", operIds).Error; err != nil {
		return R.FailResult(err)
	}
	return R.ReturnSuccess("操作成功")
}

// ClearLoginlog 清空**本租户**的登录日志。
//
// 原来是一句 `truncate table mon_login_log`：任何租户的管理员点一下「清空」，
// 所有租户的登录日志一起消失。多租户下这不是「顺手」，是数据毁灭。
func ClearLoginlog(ctx context.Context) R.Result {
	tid := tenant.Current(ctx)
	if err := tenant.DB(ctx).Model(&SysLogininfor{}).Where("tenant_id = ?", tid).Delete(SysLogininfor{}).Error; err != nil {
		return R.FailResult(err)
	}
	return R.ReturnSuccess("操作成功")
}

func UnlockByUserName(userName string) {
	/*在redis 里面删除*/

}
