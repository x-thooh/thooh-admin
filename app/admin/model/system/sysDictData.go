package system

import (
	"context"
	"github.com/x-thooh/thooh-admin/common/json/bitx"
	"sort"
	"time"

	"github.com/x-thooh/thooh-admin/app/admin/model/tools"
	"github.com/x-thooh/thooh-admin/app/core/utils"
	"github.com/x-thooh/thooh-admin/app/core/utils/R"
	"github.com/x-thooh/thooh-admin/pkg/tenant"
)

// SysDictData model：数据库字段
type SysDictData struct {
	TenantId   string    `json:"tenantId" gorm:"column:tenant_id;default:default"` //租户码（见 pkg/tenant）
	DictCode   int       `json:"dictCode" gorm:"column:id;primaryKey"`             //表示主键
	DictSort   int       `json:"dictSort" gorm:"column:ornum"`
	DictLabel  string    `json:"dictLabel" gorm:"column:dalab"`
	DictValue  string    `json:"dictValue" gorm:"column:daval"`
	DictType   string    `json:"dictType" gorm:"column:dicid"`
	CssClass   string    `json:"CssClass" gorm:"-"`
	ListClass  string    `json:"listClass" gorm:"column:shsty"`
	IsDefault  string    `json:"isDefault" gorm:"column:detag"`
	Status     bitx.Str  `json:"status" gorm:"column:avtag"`
	CreateBy   string    `json:"createBy" gorm:"-"`
	CreateTime time.Time `json:"createTime" gorm:"column:crtim;type:datetime;autoCreateTime"`
	UpdateBy   string    `json:"updateBy" gorm:"-"`
	UpdateTime time.Time `json:"updateTime" gorm:"column:uptim;type:datetime;autoCreateTime"`
	Remark     string    `json:"remark" gorm:"column:notes"`
}

func OrderByDictSortAsc(dictDataList []SysDictData) {
	sort.Sort(ByDictSort(dictDataList))
}

type ByDictSort []SysDictData

func (d ByDictSort) Len() int      { return len(d) }
func (d ByDictSort) Swap(i, j int) { d[i], d[j] = d[j], d[i] }

// Less 正序
func (d ByDictSort) Less(i, j int) bool { return d[i].DictSort < d[j].DictSort }

// TableName 指定数据库表名称
func (SysDictData) TableName() string {
	return "tool_dict_data"
}

func SelectDictDataByType(ctx context.Context, dictType string) []SysDictData {
	var dictData []SysDictData
	tid := tenant.Current(ctx)
	tenant.DB(ctx).Raw("select * from tool_dict_data where tenant_id = ? and avtag = 1 and dicid = ? order by ornum", tid, dictType).Scan(&dictData)
	return dictData
}

// 分页查询
func SelectDictDataList(ctx context.Context, params tools.SearchTableDataParam, isPage bool) tools.TableDataInfo {
	var pageNum = params.PageNum
	var pageSize = params.PageSize
	sysDictData := params.Other.(SysDictData)
	offset := (pageNum - 1) * pageSize
	var total int64
	var rows []SysDictData

	var db = tenant.DB(ctx).Model(&rows)

	var dictLabel = sysDictData.DictLabel
	if dictLabel != "" {
		db.Where("dalab = ?", dictLabel)
	}
	var dictType = sysDictData.DictType
	if dictType != "" {
		db.Where("dicid like concat('%', ?, '%')", dictType)
	}
	var status = sysDictData.Status
	if status != "" {
		db.Where("avtag = ?", status)
	}

	db.Order("ornum asc")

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

func FindDictCodeById(ctx context.Context, dictCode string) SysDictData {
	var dictData SysDictData
	err := tenant.DB(ctx).Where("id = ?", dictCode).First(&dictData).Error
	if err != nil {
		panic(R.FailResult(err))
	}
	return dictData
}

func SaveDictData(ctx context.Context, dictDataParam SysDictData) R.Result {
	isDefault := dictDataParam.IsDefault
	if isDefault == "" {
		dictDataParam.IsDefault = "N"
	}
	if dictDataParam.DictCode == 0 {
		dictDataParam.DictCode = int(utils.NextIntId())
	}
	err := tenant.DB(ctx).Model(&SysDictData{}).Create(&dictDataParam).Error
	if err != nil {
		return R.FailResult(err)
	}
	return R.ReturnSuccess("操作成功")
}

func EditDictData(ctx context.Context, dictDataParam SysDictData) R.Result {
	err := tenant.DB(ctx).Updates(&dictDataParam).Error
	if err != nil {
		return R.FailResult(err)
	}
	return R.ReturnSuccess("操作成功")
}

func DeleteDictData(ctx context.Context, dictCodes string) R.Result {
	var ids = utils.Split(dictCodes)

	// 获取事务对象并保存
	tx := tenant.DB(ctx).Begin()
	if tx.Error != nil {
		return R.ReturnFailMsg(tx.Error.Error())
	}

	for i := 0; i < len(ids); i++ {
		id := ids[i]
		err := tx.Where("id = ?", id).Delete(&SysDictData{}).Error
		if err != nil {
			tx.Rollback()
			return R.FailResult(err)
		}
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		return R.FailResult(err)
	}

	return R.ReturnSuccess("操作成功")
}
