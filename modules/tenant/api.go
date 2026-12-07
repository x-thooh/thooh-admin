package tenant

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/x-thooh/thooh-admin/app/core/utils/R"
	"github.com/x-thooh/thooh-admin/common/r"
	apptenant "github.com/x-thooh/thooh-admin/pkg/tenant"
)

// List 列出控制面里的租户。这张表是平台资产：平台运营看全部租户，租户自己看不到别人的行。
//
// 这里用 Platform() 而不是 DB(ctx)：ctl_tenant 没有 tenant_id 列，
// 按租户限定反而查不到任何行。
func List(c *gin.Context) {
	var rows []CtlTenant
	if err := apptenant.Platform().Order("crtim").Find(&rows).Error; err != nil {
		R.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, r.Ok(rows))
}

type CreateBo struct {
	Code      string `json:"code" binding:"required"`
	Name      string `json:"name" binding:"required"`
	Isolation string `json:"isolation"`
}

// Create 开户：写一行 ctl_tenant，然后把这个租户的最小环境种出来。
//
// 幂等性由 Provision 保证（已有 admin 用户就跳过），所以重复调这个接口不会造出
// 第二套角色与组织——两次调用都返回成功，但数据只有一份。
func Create(c *gin.Context) {
	var bo CreateBo
	if err := c.ShouldBind(&bo); err != nil {
		R.FailParam(c, fmt.Errorf("参数不能为空"))
		return
	}
	if bo.Isolation == "" {
		bo.Isolation = IsolationRow
	}
	t := CtlTenant{Code: bo.Code, Name: bo.Name, Isolation: bo.Isolation, Status: StatusActive}
	if err := apptenant.Platform().Create(&t).Error; err != nil {
		R.FailErr(c, err)
		return
	}
	if err := Provision(c.Request.Context(), t); err != nil {
		R.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, r.Ok(t))
}
