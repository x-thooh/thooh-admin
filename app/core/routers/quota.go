package routers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/x-thooh/thooh-admin/app/core/utils/R"
	modtenant "github.com/x-thooh/thooh-admin/modules/tenant"
	apptenant "github.com/x-thooh/thooh-admin/pkg/tenant"
)

// quotaGate 把限额从「只算不用」接到真实请求路径上。
//
// 之前 quota.Check 全仓零调用方：四个限额各有读取方，但没有任何请求真的被拦——「超限即
// 拒绝」只在单测里成立。这一层补上那个缺口。
//
// 挂在 tenant.Resolve 之后（要读得到租户）、permGate 之前（没权限的请求不该先算配额，
// 但更不该绕开限流再被拒——顺序上先限流更省事，两者都不涉及写库，谁先谁后只影响计数）。
func quotaGate() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		tid, ok := apptenant.FromContext(ctx)
		if !ok || tid == "" {
			c.Next()
			return
		}

		// QPS：每个请求算一次。只动进程内计数，不落 ctl_usage。
		if err := modtenant.Check(ctx, modtenant.QuotaQPS, 1); err != nil {
			c.JSON(http.StatusOK, R.ReturnFailMsg("请求过于频繁：超出本租户的 QPS 限额"))
			c.Abort()
			return
		}
		modtenant.HitQPS(ctx)

		// 资源型限额：只在真正产生资源的那几个写接口上判。
		if kind, delta := quotaOf(c.Request.Method, c.Request.URL.Path); kind != "" {
			if err := modtenant.Check(ctx, kind, delta); err != nil {
				c.JSON(http.StatusOK, R.ReturnFailMsg("超出本租户的 "+kind+" 限额，请联系平台运营调整"))
				c.Abort()
				return
			}
		}
		c.Next()
	}
}

// quotaOf 把「会产生资源」的写接口映射到限额。
//
// delta 是这一次操作预计新增的量：用户 +1。存储是 0 而不是文件大小——中间件跑在
// handler 之前，body 还没读，量算不出来；0 的含义是「已经超了就拦」，这与
// 「这次加上去会不会超」是两个判据，写在这里不假装知道文件多大。
//
// 路径按注册时的那一份写（gin 的 URL.Path），不是拼接出来的：拼接点写错，
// 配额就静默失效，而失效与「没超」长得一样。
func quotaOf(method, path string) (string, int64) {
	if method != http.MethodPost {
		return "", 0
	}
	switch path {
	case "/sys/user":
		return modtenant.QuotaUsers, 1
	case "/common/upload", "/common/uploads":
		return modtenant.QuotaStorage, 0
	}
	return "", 0
}
