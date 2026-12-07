package actor

type SysActor struct {
	TenantId string `json:"tenantId" gorm:"column:tenant_id;default:default"` //租户码（见 pkg/tenant）
	Id       string `json:"id" gorm:"primaryKey"`                             //主键ID
	Name     string `json:"name"`                                             //名称
	Type     int    `json:"type"`                                             //组织元素类型
}

func (SysActor) TableName() string {
	return "sys_actor"
}
