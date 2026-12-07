package system

import (
	"context"
	"github.com/x-thooh/thooh-admin/app/admin/model/tools"
	utils2 "github.com/x-thooh/thooh-admin/app/core/utils"
	"github.com/x-thooh/thooh-admin/app/core/utils/R"
	"github.com/x-thooh/thooh-admin/common/json/bitx"
	"github.com/x-thooh/thooh-admin/pkg/tenant"
	"time"
)

type SysNotice struct {
	TenantId      string    `json:"tenantId" gorm:"column:tenant_id;default:default"` //租户码（见 pkg/tenant）
	NoticeId      int       `json:"noticeId" gorm:"column:id;primaryKey"`             //表示主键
	NoticeTitle   string    `json:"noticeTitle" gorm:"column:name"`
	NoticeType    string    `json:"noticeType" gorm:"column:type"`
	NoticeContent string    `json:"noticeContent" gorm:"column:cont"`
	Status        bitx.Str  `json:"status" gorm:"column:avtag"`
	CreateBy      string    `json:"createBy" gorm:"-"`
	CreateTime    time.Time `json:"createTime" gorm:"column:crtim;type:datetime;autoCreateTime"`
	UpdateBy      string    `json:"updateBy" gorm:"-"`
	UpdateTime    time.Time `json:"updateTime" gorm:"column:uptim;type:datetime;autoCreateTime"`
	Remark        string    `json:"remark" gorm:"column:notes"`
}

// TableName 指定数据库表名称
func (SysNotice) TableName() string {
	return "sys_notice"
}

func SelectSysNoticeList(ctx context.Context, params tools.SearchTableDataParam, isPage bool) tools.TableDataInfo {
	var pageNum = params.PageNum
	var pageSize = params.PageSize
	sysRoles := params.Other.(SysNotice)

	offset := (pageNum - 1) * pageSize
	var total int64
	var rows []SysNotice
	var db = tenant.DB(ctx).Model(&rows)

	var noticeTitle = sysRoles.NoticeTitle
	if noticeTitle != "" {
		db.Where("name like concat('%', ?, '%')", noticeTitle)
	}

	var noticeType = sysRoles.NoticeType
	if noticeType != "" {
		db.Where("type = ?", noticeType)
	}

	var createBy = sysRoles.CreateBy
	if createBy != "" {
		db.Where("1 = 1") // dump 无 create_by 列
	}

	var beginTime = params.Params.BeginTime
	var endTime = params.Params.EndTime

	if beginTime != "" {
		//Loc, _ := time.LoadLocation("Asia/Shanghai")
		//startTime1, _ := time.ParseInLocation(constants.DateFormat, beginTime, Loc)
		//endTime = endTime + " 23:59:59"
		//endTime1, _ := time.ParseInLocation(constants.TimeFormat, endTime, Loc)
		startTime1, endTime1 := utils2.GetBeginAndEndTime(beginTime, endTime)
		db.Where("crtim >= ?", startTime1)
		db.Where("crtim <= ?", endTime1)
	}

	if err := db.Count(&total).Error; err != nil {
		return tools.Fail()
	}

	if isPage {
		if err := db.Limit(pageSize).Offset(offset).Find(&rows).Error; err != nil {
			return tools.Fail()
		}
	} else {
		if err := db.Find(&rows).Error; err != nil {
			return tools.Fail()
		}
	}

	if rows == nil {
		return tools.Fail()
	} else {
		return tools.Success(rows, total)
	}

}

func FindNoticeInfoById(ctx context.Context, noticeId string) SysNotice {
	var notice SysNotice
	err := tenant.DB(ctx).Where("id = ?", noticeId).First(&notice).Error
	if err != nil {
		panic(R.FailResult(err))
	}
	return notice
}

func SaveNotice(ctx context.Context, sysNotice SysNotice) R.Result {
	if sysNotice.NoticeId == 0 {
		sysNotice.NoticeId = int(utils2.NextIntId())
	}
	err := tenant.DB(ctx).Model(&SysNotice{}).Create(&sysNotice).Error
	if err != nil {
		return R.FailResult(err)
	}
	return R.ReturnSuccess("操作成功")
}

func UploadNotice(ctx context.Context, sysNotice SysNotice) R.Result {
	err := tenant.DB(ctx).Updates(&sysNotice).Error
	if err != nil {
		return R.FailResult(err)
	}
	return R.ReturnSuccess("操作成功")
}

func DeleteNotice(ctx context.Context, noticeIds string) R.Result {
	ids := utils2.Split(noticeIds)
	for i := 0; i < len(ids); i++ {
		id := ids[i]
		err := tenant.DB(ctx).Where("id = ?", id).Delete(&SysNotice{}).Error
		if err != nil {
			return R.FailResult(err)
		}
	}
	return R.ReturnSuccess("操作成功")
}
