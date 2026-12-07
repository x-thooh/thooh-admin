package system

// SysUserPost model：数据库字段
type SysUserPost struct {
	TenantId string `json:"tenantId" gorm:"column:tenant_id;default:default"` //租户码（见 pkg/tenant）
	PostId   string `json:"column:postId"`
	UserId   string `json:"userId"`
}

// TableName 指定数据库表名称
func (SysUserPost) TableName() string {
	return "sys_post_actor"
}
