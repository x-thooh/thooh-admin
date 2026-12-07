package role

import (
	"github.com/x-thooh/thooh-admin/common/json/boolx"
	"github.com/x-thooh/thooh-admin/common/json/timex"
	"github.com/x-thooh/thooh-admin/common/r"
)

type SysRole struct {
	TenantId string      `json:"tenantId" gorm:"column:tenant_id;default:default"` //租户码（见 pkg/tenant）
	Id       int64       `json:"id" gorm:"type:bigint;primaryKey"`                 //主键ID
	Name     string      `json:"name" gorm:"type:varchar(255)"`                    //名称
	Type     int         `json:"type"  gorm:"type:int"`                            //类型
	Scope    int         `json:"scope"  gorm:"type:int"`                           //数据权限
	Notes    string      `json:"notes" gorm:"type:varchar(128)"`                   //备注
	Ornum    int         `json:"ornum" gorm:"type:int"`                            //排序号
	Crtim    timex.Time  `json:"crtim"  gorm:"type:datetime"`                      //创建时间
	Uptim    timex.Time  `json:"uptim" gorm:"type:datetime"`                       //更新时间
	Cruid    string      `json:"cruid" gorm:"type:varchar(36)"`                    //创建人ID
	Cruna    string      `json:"cruna" gorm:"-"`                                   //创建人名称
	Upuid    string      `json:"upuid" gorm:"type:varchar(36)"`                    //更新人ID
	Upuna    string      `json:"upuna" gorm:"-"`                                   //更新人名称
	Avtag    boolx.Bool  `json:"avtag"`                                            //可用标记
	Actors   []r.SidName `json:"actors" gorm:"-"`                                  //包含成员
	Menus    []int64     `json:"menus" gorm:"-"`                                   //包含菜单
	Apis     []int64     `json:"apis" gorm:"-"`                                    //包含接口
}

func (SysRole) TableName() string {
	return "sys_role"
}

type SysRoleActor struct {
	TenantId string `json:"tenantId" gorm:"column:tenant_id;default:default"` //租户码（见 pkg/tenant）
	Rid      int64  `gorm:"primaryKey"`
	Aid      string `gorm:"primaryKey"`
}

func (SysRoleActor) TableName() string {
	return "sys_role_actor"
}

type SysRoleMenu struct {
	TenantId string `json:"tenantId" gorm:"column:tenant_id;default:default"` //租户码（见 pkg/tenant）
	Rid      int64  `gorm:"primaryKey"`
	Mid      int64  `gorm:"primaryKey"`
}

func (SysRoleMenu) TableName() string {
	return "sys_role_menu"
}

type SysRoleApi struct {
	TenantId string `json:"tenantId" gorm:"column:tenant_id;default:default"` //租户码（见 pkg/tenant）
	Rid      int64  `gorm:"primaryKey"`
	Aid      int64  `gorm:"primaryKey"`
}

func (SysRoleApi) TableName() string {
	return "sys_role_api"
}
