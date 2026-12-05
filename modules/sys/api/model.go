package api

import (
	"github.com/x-thooh/thooh-admin/common/json/boolx"
	"github.com/x-thooh/thooh-admin/common/json/timex"
)

type SysApi struct {
	Id    int64      `json:"id" gorm:"type:bigint;primaryKey"` //主键ID
	Name  string     `json:"name" gorm:"type:varchar(255)"`    //名称
	Menid int64      `json:"menid" gorm:"type:bigint"`         //所属菜单ID
	Type  string     `json:"type"  gorm:"type:varchar(32)"`    //类型
	Perm  string     `json:"perm"  gorm:"type:varchar(64)"`    //权限字符
	Code  int64      `json:"code"  gorm:"type:bigint"`         //权限代码
	Pos   int        `json:"pos"  gorm:"type:int"`             //权限位
	Notes string     `json:"notes" gorm:"type:varchar(128)"`   //备注
	Ornum int        `json:"ornum" gorm:"type:int"`            //排序号
	Crtim timex.Time `json:"crtim"  gorm:"type:datetime"`      //创建时间
	Uptim timex.Time `json:"uptim" gorm:"type:datetime"`       //更新时间
	//Cruid string     `json:"cruid" gorm:"type:varchar(36)"`    //创建人ID
	//Upuid string     `json:"upuid" gorm:"type:varchar(36)"`    //更新人ID
	Avtag boolx.Bool `json:"avtag"` //可用标记
}

func (SysApi) TableName() string {
	return "sys_api"
}

// SysApiRule 是「哪个请求要哪个权限」的规则行（T-47 从 Go 手写表搬到数据侧）。
//
// 为什么一行一条路由而不是一个权限一行：一个权限码对应多条路由
// （`system:user:edit` 实测管 9 条），一行放不下。
// 为什么存 Apiid 而不是 Perm 字符串：sys_api 是权限字典，改权限码只改一处；
// 两张表各存一份 perm，漏改一处就是静默不设防。
type SysApiRule struct {
	Id     int64      `json:"id" gorm:"type:bigint;primaryKey"`                         //主键ID
	Apiid  int64      `json:"apiid" gorm:"type:bigint;index"`                           //sys_api.id
	Method string     `json:"method" gorm:"type:varchar(8)"`                            //HTTP 方法
	Path   string     `json:"path" gorm:"type:varchar(128);uniqueIndex:uk_method_path"` //路径模式
	Notes  string     `json:"notes" gorm:"type:varchar(255)"`                           //备注
	Crtim  timex.Time `json:"crtim" gorm:"type:datetime"`                               //创建时间
	Uptim  timex.Time `json:"uptim" gorm:"type:datetime"`                               //更新时间
}

func (SysApiRule) TableName() string {
	return "sys_api_rule"
}
