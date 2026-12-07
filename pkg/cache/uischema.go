package cache

import "github.com/x-thooh/thooh-admin/pkg/cache/redisCache"

// ui:schema:<租户>:<资源> 是 UI 契约的缓存键。
//
// 放在 pkg 而不是 modules/ui：写元数据的模块（tool/form）与读契约的模块（ui）
// 都要用它，而 modules 之间不许互相 import（LAY002）。pkg 是它们共同的下游。
const uiSchemaPrefix = "ui:schema:"

// UISchemaKey 拼键。租户必须在键里：tool_form 是租户数据，同一个资源名在
// 两个租户下的表单形状可能不同，不带租户前缀就是把 A 的契约发给 B。
func UISchemaKey(tenantCode, resource string) string {
	return uiSchemaPrefix + tenantCode + ":" + resource
}

// InvalidateUISchema 在元数据写操作之后清掉那一份。
func InvalidateUISchema(tenantCode, resource string) {
	_, _ = redisCache.NewRedisCache().Del(UISchemaKey(tenantCode, resource))
}
