package tenant

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	utils2 "github.com/x-thooh/thooh-admin/app/core/utils"
	"github.com/x-thooh/thooh-admin/app/core/utils/R"
	"github.com/x-thooh/thooh-admin/app/core/utils/jwt"
	"github.com/x-thooh/thooh-admin/common/r"
)

type PlatformLoginBo struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// PlatformLogin 是平台运营的登录入口，只查 ctl_platform_user。
//
// 与租户登录分开是刻意的：合并成一个入口的话，「这个账号属于哪个租户」就要在登录时
// 靠猜（先查租户表还是先查控制面？）。分开之后，一个 token 属于哪一类身份由它自己
// 的 kind 声明，Gate 按路径前缀校验（见 gate.go）。
func PlatformLogin(c *gin.Context) {
	var bo PlatformLoginBo
	if err := c.ShouldBind(&bo); err != nil {
		R.FailParam(c, err)
		return
	}
	u, err := FindPlatformUser(c.Request.Context(), bo.Username)
	if err != nil {
		R.FailErr(c, err)
		return
	}
	if !utils2.PasswordVerify(bo.Password, u.Password) {
		c.JSON(http.StatusOK, R.ReturnFailMsg("用户名或密码错误"))
		return
	}
	tokenId := uuid.New().String()
	token, err := jwt.CreateToken(u.Username, u.Id, "", jwt.KindPlatform, "", tokenId)
	if err != nil {
		R.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, r.Ok(gin.H{"token": token, "kind": jwt.KindPlatform}))
}
