package system

import (
	"context"
	"github.com/x-thooh/thooh-admin/app/core/utils/R"
	"github.com/x-thooh/thooh-admin/pkg/tenant"
)

type SysRoleMenu struct {
	TenantId string `json:"tenantId" gorm:"column:tenant_id;default:default"` //租户码（见 pkg/tenant）
	RoleId   int    `json:"roleId" gorm:"column:rid"`
	MenuId   int    `json:"menuId" gorm:"column:mid"`
}

// TableName 指定数据库表名称
func (SysRoleMenu) TableName() string {
	return "sys_role_menu"
}

// 删除角色与菜单关联
func DeleteRoleMenu(ctx context.Context, roleIds string) {
	sql := "delete from sys_role_menu where rid in ( " + roleIds + " )"
	err := tenant.DB(ctx).Exec(sql).Error
	if err != nil {
		panic(R.FailResult(err))
	}
}

// 通过角色ID删除角色和菜单关联
func DeleteRoleMenuByRoleId(ctx context.Context, roleId string) {
	sql := "delete from sys_role_menu where rid = " + roleId
	err := tenant.DB(ctx).Exec(sql).Error
	if err != nil {
		panic(R.FailResult(err))
	}
}
