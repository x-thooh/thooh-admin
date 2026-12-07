package user

import (
	"github.com/x-thooh/thooh-admin/common/json/boolx"
	"github.com/x-thooh/thooh-admin/common/json/timex"
)

type SysUser struct {
	Id       string     `json:"id" gorm:"primaryKey"`                                              //主键ID
	Name     string     `json:"name"`                                                              //名称
	Username string     `json:"username" gorm:"column:username;type:varchar(32)"`                  //用户名（账号）
	TenantId string     `json:"tenantId" gorm:"column:tenant_id;type:varchar(32);default:default"` //租户码（见 pkg/tenant）
	Password string     `json:"password,omitempty"`                                                //口令（散列）；出站置空后 omitempty 让字段不再出现
	Email    string     `json:"email" gorm:"column:email;type:varchar(32)"`                        //邮箱
	Monum    string     `json:"monum" gorm:"column:monum;type:varchar(16)"`                        //手机号
	Gender   string     `json:"gender"`                                                            //性别
	Orgid    string     `json:"orgid"`                                                             //部门ID
	Orgna    string     `json:"orgna" gorm:"-"`                                                    //部门名称
	Tier     string     `json:"tier"`                                                              //层级,以“_”隔开
	Job      string     `json:"job"`                                                               //职务
	Avatar   string     `json:"avatar"`                                                            //头像URL
	Loip     string     `json:"loip"`                                                              //登录IP
	Lotim    timex.Time `json:"lotim"`                                                             //登录时间
	Catag    boolx.Bool `json:"catag"`                                                             //缓存标记
	Type     int64      `json:"type"`                                                              //用户类型
	Label    string     `json:"label"`                                                             //标签
	Notes    string     `json:"notes"`                                                             //备注
	Ornum    int        `json:"ornum"`                                                             //排序号
	Avtag    boolx.Bool `json:"avtag"`                                                             //可用标记
	Crtim    timex.Time `json:"crtim"`                                                             //创建时间
	Uptim    timex.Time `json:"uptim"`                                                             //更新时间
	Cruid    string     `json:"cruid"`                                                             //创建人ID
	Upuid    string     `json:"upuid"`                                                             //更新人ID
}

func (SysUser) TableName() string {
	return "sys_user"
}
