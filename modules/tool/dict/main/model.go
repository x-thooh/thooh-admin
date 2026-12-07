package dict

import (
	"github.com/x-thooh/thooh-admin/common/json/boolx"
	"github.com/x-thooh/thooh-admin/common/json/timex"
)

type ToolDict struct {
	TenantId string     `json:"tenantId" gorm:"column:tenant_id;default:default"` //租户码（见 pkg/tenant）
	Id       int64      `json:"id" gorm:"type:bigint;primaryKey"`                 //主键ID
	Name     string     `json:"name" gorm:"type:varchar(255)"`                    //名称
	Code     string     `json:"code" gorm:"type:varchar(32)"`                     //字典代码
	Catid    int64      `json:"catid" gorm:"type:bigint"`                         //字典分类ID
	Notes    string     `json:"notes" gorm:"type:varchar(128)"`                   //备注
	Crtim    timex.Time `json:"crtim"  gorm:"type:datetime"`                      //创建时间
	Uptim    timex.Time `json:"uptim" gorm:"type:datetime"`                       //更新时间
	//Cruid string     `json:"cruid" gorm:"type:varchar(36)"`    //创建人ID
	//Cruna string     `json:"cruna" gorm:"-"`                   //创建人姓名
	//Upuid string     `json:"upuid" gorm:"type:varchar(36)"`    //更新人ID
	//Upuna string     `json:"upuna" gorm:"-"`                   //更新人姓名
	Avtag boolx.Bool `json:"avtag"`                 //可用标记
	Ornum int        `json:"ornum" gorm:"type:int"` //排序号
}

func (ToolDict) TableName() string {
	return "tool_dict"
}

type DictDataVo struct {
	Label string `json:"label"` //数据标签
	Value string `json:"value"` //数据键值
	Shsty string `json:"shsty"` //显示样式
}
