package routers

import (
	"net/http"
	"strings"

	"github.com/x-thooh/thooh-admin/app/admin/model/system"
	"github.com/x-thooh/thooh-admin/app/core/utils/R"

	"github.com/gin-gonic/gin"
)

// guardResources 是「路径第一段 → 第二段 → 权限码资源」的映射。
// 只覆盖高危写接口所在的两个命名空间：/sys/*（新模块）与 /system/*（系统自带）。
// 表里没有的命名空间不拦——判不了就不冒充守住了，漏的面写在看板 T-43 里。
var guardResources = map[string]map[string]string{
	"sys": {
		"user": "system:user", "role": "system:role", "menu": "system:menu",
		"config": "system:config", "api": "system:api", "org": "system:dept",
		"post": "system:post", "notice": "system:notice",
		"group": "system:group", "groupc": "system:groupc",
	},
	"system": {
		"user": "system:user", "role": "system:role", "menu": "system:menu",
		"config": "system:config", "dept": "system:dept", "post": "system:post",
		"notice": "system:notice", "dict": "system:dict",
	},
}

// selfServicePrefix 是自助接口：改自己的资料不该被资源级权限挡住，
// 挡住等于普通用户连头像都换不了。
var selfServicePrefix = []string{"/system/user/profile"}

// permOverride 点名少数不按「DELETE→remove / 其余→edit」取后缀的写接口。
var permOverride = map[string]string{
	"/system/user/resetPwd": "system:user:password",
}

// requiredPerm 判定一次请求要什么权限。guarded=false 表示这道门不管它。
//
// WHY 写方法按动作取后缀：DELETE→remove，POST/PUT→edit。因为 dump 的 sys_api 里
// 没有 system:*:add（73 条 perm 中 :add 只有 demo/bpmbus 的 5 条），新增与修改只能
// 共用 edit。这是取舍不是遗漏，补 :add 另记看板 T-44。
func requiredPerm(method, path string) (perm string, guarded bool) {
	if method != http.MethodPost && method != http.MethodPut && method != http.MethodDelete {
		return "", false
	}
	for _, p := range selfServicePrefix {
		if strings.HasPrefix(path, p) {
			return "", false
		}
	}
	seg := strings.Split(strings.TrimPrefix(path, "/"), "/")
	if len(seg) < 2 {
		return "", false
	}
	res, ok := guardResources[seg[0]]
	if !ok {
		return "", false
	}
	code, ok := res[seg[1]]
	if !ok {
		return "", false
	}
	if p, hit := permOverride[path]; hit {
		return p, true
	}
	if method == http.MethodDelete {
		return code + ":remove", true
	}
	return code + ":edit", true
}

// hasPerm 认字面通配 *:*:*——与前端 hasPermi 的判据保持一致，否则同一个人在
// 前端看得见按钮、后端却拒，症状比越权更难查。
func hasPerm(perms []string, want string) bool {
	for _, p := range perms {
		if p == "*:*:*" || p == want {
			return true
		}
	}
	return false
}

// permGate 按权限码校验写请求，必须挂在 jwt.Gate() 之后——它要读 Gate 放进上下文的 userId。
//
// WHY 复用 system.GetMenuPermission 而不自己查库：那个函数本就有 IsAdmin→*:*:* 的短路，
// 是既有实现，不是本轮新增的特判（T-39 的 ② 仍未裁定）。admin 因此不会被自己锁在门外——
// dump 缺 9 条 system:*:add，若按数据给权限，admin 连新增用户都做不了。
func permGate() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		perm, guarded := requiredPerm(ctx.Request.Method, ctx.Request.URL.Path)
		if !guarded {
			ctx.Next()
			return
		}
		uid, _ := ctx.Get("userId")
		userId, _ := uid.(string)
		if userId == "" {
			ctx.JSON(http.StatusOK, R.ReturnFailMsg("认证失败"))
			ctx.Abort()
			return
		}
		if !hasPerm(system.GetMenuPermission(system.SysUser{UserId: userId}), perm) {
			ctx.JSON(http.StatusOK, R.ReturnFailMsg("没有权限执行该操作"))
			ctx.Abort()
			return
		}
		ctx.Next()
	}
}
