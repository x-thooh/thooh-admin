package tenant

import (
	"context"
	"errors"
	"fmt"

	"github.com/x-thooh/thooh-admin/common/json/timex"
	apptenant "github.com/x-thooh/thooh-admin/pkg/tenant"
)

// CtlPlatformUser 是**平台运营**的身份，与任何租户里的用户都不是同一类东西。
//
// 为什么不在 sys_user 上加个「是不是平台运营」的列：sys_user 是租户数据，
// 每个租户都有一份；平台运营不隶属于任何租户，把它塞进某一张租户表，
// 就等于让「谁是平台运营」这件事取决于那个租户还在不在。
type CtlPlatformUser struct {
	Id string `json:"id" gorm:"column:id;type:varchar(36);primaryKey"`
	// 列宽必须钉死：模型里不写 type 时 gorm 按 longtext 处理，而这张表上有 uk_username，
	// 把 username 改成 longtext 会被 MySQL 拒（1170 BLOB/TEXT used in key specification）
	Username string     `json:"username" gorm:"column:username;type:varchar(32);uniqueIndex:uk_username"`
	Password string     `json:"-" gorm:"column:password;type:varchar(64)"`
	Status   string     `json:"status" gorm:"column:status;default:active"`
	Crtim    timex.Time `json:"crtim" gorm:"column:crtim"`
}

func (CtlPlatformUser) TableName() string {
	return "ctl_platform_user"
}

var ErrPlatformUserNotFound = errors.New("平台运营账号不存在或已停用")

// FindPlatformUser 按用户名找平台运营。查询不带宽严条件，也不用租户句柄——
// 这张表在控制面，天然跨租户（它不属于任何租户）。
func FindPlatformUser(ctx context.Context, username string) (CtlPlatformUser, error) {
	var u CtlPlatformUser
	err := apptenant.Platform().WithContext(ctx).
		Where("username = ? AND status = ?", username, "active").First(&u).Error
	if err != nil {
		return u, fmt.Errorf("%w：%s", ErrPlatformUserNotFound, username)
	}
	return u, nil
}

// OwnerID 返回某个租户的超管用户 id。控制面读，不需要租户上下文。
//
// 这是 `IsTenantOwner` 的判据来源：超管不是「id 长得像 u1」这种约定，
// 而是 ctl_tenant 里写着的那一行。
func OwnerID(ctx context.Context, tenantCode string) (string, error) {
	var t CtlTenant
	if err := apptenant.Platform().WithContext(ctx).
		Select("owner_id").Where("code = ?", tenantCode).First(&t).Error; err != nil {
		return "", fmt.Errorf("查租户 %q 的超管失败：%w", tenantCode, err)
	}
	return t.OwnerId, nil
}
