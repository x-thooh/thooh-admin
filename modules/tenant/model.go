// Package tenant 是控制面：租户是谁、用哪种隔离、什么时候开的、什么时候停。
//
// 它本身不带 tenant_id 列——这张表就是「租户」这个维度本身，给它加租户列是循环定义。
// 数据面的表才有 tenant_id（清单见 .harness/specs/tenant-tables.json）。
package tenant

import "github.com/x-thooh/thooh-admin/common/json/timex"

// 隔离策略（D-35）。策略是**租户级字段**，不是全局配置：一份部署同时服务三档。
const (
	IsolationRow    = "row"    // 共享表 + tenant_id
	IsolationSchema = "schema" // 同实例、每租户一个 schema
	IsolationDB     = "db"     // 每租户独立实例
)

// 租户状态闭集（TEN005）。注销走软删 + 冷静期，不直接 DELETE。
const (
	StatusActive    = "active"    // 正常
	StatusSuspended = "suspended" // 暂停：能登录但拒绝业务请求
	StatusClosed    = "closed"    // 已注销：deleted_at 必须非空
)

type CtlTenant struct {
	Code      string     `json:"code" gorm:"column:code;primaryKey"` // 租户码，就是各表的 tenant_id
	Name      string     `json:"name" gorm:"column:name"`
	Isolation string     `json:"isolation" gorm:"column:isolation;default:row"`
	OwnerId   string     `json:"ownerId" gorm:"column:owner_id"` // 本租户超管（T-68：超管只在本租户内是超管）
	Status    string     `json:"status" gorm:"column:status;default:active"`
	Dsn       string     `json:"dsn" gorm:"column:dsn"` // 仅 schema/db 策略用
	ExpireAt  timex.Time `json:"expireAt" gorm:"column:expire_at"`
	DeletedAt timex.Time `json:"deletedAt" gorm:"column:deleted_at"` // 软删 + 冷静期
	Crtim     timex.Time `json:"crtim" gorm:"column:crtim"`
	Uptim     timex.Time `json:"uptim" gorm:"column:uptim"`
}

func (CtlTenant) TableName() string {
	return "ctl_tenant"
}

// ValidStatus 是 TEN005 的判据：状态只能取闭集，且注销必须带删除时间。
func ValidStatus(status, deletedAt string) bool {
	switch status {
	case StatusActive, StatusSuspended:
		return deletedAt == ""
	case StatusClosed:
		return deletedAt != ""
	}
	return false
}
