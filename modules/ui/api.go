package ui

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/x-thooh/thooh-admin/app/core/utils/R"
	"github.com/x-thooh/thooh-admin/common/r"
	pkgcache "github.com/x-thooh/thooh-admin/pkg/cache"
	"github.com/x-thooh/thooh-admin/pkg/cache/redisCache"
	apptenant "github.com/x-thooh/thooh-admin/pkg/tenant"
)

const cacheTTL = 10 * time.Minute

// 键与失效放在 pkg/cache：写元数据的 tool/form 也要清同一份缓存，
// 而 modules 之间不许互相 import（LAY002）。
func cacheKey(tenantCode, resource string) string { return pkgcache.UISchemaKey(tenantCode, resource) }

// GetSchema 返回某个资源的四段契约。
func GetSchema(c *gin.Context) {
	resource := c.Param("resource")
	if resource == "" {
		R.FailParam(c, errNoResource)
		return
	}
	ctx := c.Request.Context()
	key := cacheKey(apptenant.Current(ctx), resource)
	if cached, err := redisCache.NewRedisCache().Get(key); err == nil && cached != "" {
		c.Data(http.StatusOK, "application/json", []byte(cached))
		return
	}
	s, err := Build(ctx, resource)
	if err != nil {
		R.FailErr(c, err)
		return
	}
	body, err := json.Marshal(s)
	if err != nil {
		R.FailErr(c, err)
		return
	}
	_ = redisCache.NewRedisCache().Put(key, string(body), cacheTTL)
	c.Data(http.StatusOK, "application/json", body)
}

// ListResources 给前端与运维看「契约覆盖了哪些资源」。
func ListResources(c *gin.Context) {
	names, err := resources(c.Request.Context())
	if err != nil {
		R.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, r.Ok(names))
}
