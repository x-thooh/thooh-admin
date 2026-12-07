package system

import (
	"context"
	"github.com/x-thooh/thooh-admin/common/json/bitx"
	"time"

	"github.com/x-thooh/thooh-admin/app/admin/model/tools"
	utils2 "github.com/x-thooh/thooh-admin/app/core/utils"
	"github.com/x-thooh/thooh-admin/app/core/utils/R"
	"github.com/x-thooh/thooh-admin/pkg/tenant"
)

// SysDictType model：数据库字段
type SysDictType struct {
	TenantId   string    `json:"tenantId" gorm:"column:tenant_id;default:default"` //租户码（见 pkg/tenant）
	DictId     int       `json:"dictId" gorm:"column:id;primaryKey"`               //表示主键
	DictName   string    `json:"dictName" gorm:"column:name"`
	DictType   string    `json:"dictType" gorm:"column:code"`
	Status     bitx.Str  `json:"status" gorm:"column:avtag"`
	CreateBy   string    `json:"createBy" gorm:"-"`
	CreateTime time.Time `json:"createTime" gorm:"column:crtim;type:datetime;autoCreateTime"`
	UpdateBy   string    `json:"updateBy" gorm:"-"`
	UpdateTime time.Time `json:"updateTime" gorm:"column:uptim;type:datetime;autoCreateTime"`
	Remark     string    `json:"remark" gorm:"column:notes"`
}

// TableName 指定数据库表名称
func (SysDictType) TableName() string {
	return "tool_dict"
}

// 分页查询
func SelectSysDictTypeList(ctx context.Context, params tools.SearchTableDataParam, isPage bool) tools.TableDataInfo {
	var pageNum = params.PageNum
	var pageSize = params.PageSize
	sysDictType := params.Other.(SysDictType)
	offset := (pageNum - 1) * pageSize
	var total int64
	var rows []SysDictType

	var db = tenant.DB(ctx).Model(&rows)

	var dictName = sysDictType.DictName
	if dictName != "" {
		db.Where("name like ?", "%"+dictName+"%")
	}

	var status = sysDictType.Status
	if status != "" {
		db.Where("avtag =", status)
	}

	var dictType = sysDictType.DictType
	if dictType != "" {
		db.Where("code like ?", dictType)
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

func FindTypeDictById(ctx context.Context, dictId string) SysDictType {
	var dictType SysDictType
	err := tenant.DB(ctx).Where("id = ?", dictId).First(&dictType).Error
	if err != nil {
		panic(R.FailResult(err))
	}
	return dictType
}

func SaveType(ctx context.Context, dictType SysDictType) R.Result {
	if dictType.DictId == 0 {
		dictType.DictId = int(utils2.NextIntId())
	}
	err := tenant.DB(ctx).Model(&SysDictType{}).Create(&dictType).Error
	if err != nil {
		return R.FailResult(err)
	}
	return R.ReturnSuccess("操作成功")
}

func UpdateType(ctx context.Context, dictType SysDictType) R.Result {
	err := tenant.DB(ctx).Updates(&dictType).Error
	if err != nil {
		return R.FailResult(err)
	}
	return R.ReturnSuccess("操作成功")
}

func DeleteDataType(ctx context.Context, dictIds string) R.Result {
	ids := utils2.Split(dictIds)
	for i := 0; i < len(ids); i++ {
		id := ids[i]
		err := tenant.DB(ctx).Where("id = ?", id).Delete(&SysDictType{}).Error
		if err != nil {
			return R.FailResult(err)
		}
	}
	return R.ReturnSuccess("操作成功")
}

func GetOptionSelect(ctx context.Context) R.Result {
	var sysdictType []SysDictType
	err := tenant.DB(ctx).Find(&sysdictType).Error
	if err != nil {
		panic(R.FailResult(err))
	}
	return R.ReturnSuccess(sysdictType)
}
