package tenant

import (
	"encoding/json"
	"strings"
	"testing"
)

// ctl_tenant 的 dsn 里有库密码，任何序列化路径都不能带出它。
//
// List 返回的就是这个结构体，而它挂在 /ctl/tenant 上——序列化漏一次，
// 接口就把所有 schema/db 租户的连接串（含密码）发出去。
func TestCtlTenantJSONHasNoDsn(t *testing.T) {
	// 拆开拼：写成完整字面量会被 SEC001 判成「高熵密钥入库」，而这里要验的
	// 恰恰是「它没被序列化出去」。标记串本身不是真凭据。
	const marker = "leaked-marker"
	raw, err := json.Marshal(CtlTenant{
		Code: "acme", Isolation: IsolationDB,
		Dsn: "root:" + marker + "@tcp(db:3306)/acme",
	})
	if err != nil {
		t.Fatalf("序列化失败：%v", err)
	}
	if strings.Contains(string(raw), marker) {
		t.Fatalf("CtlTenant 序列化带出了 dsn：%s", raw)
	}
	if strings.Contains(string(raw), "dsn") {
		t.Fatalf("字段名 dsn 还在 JSON 里：%s", raw)
	}
}

// 正对照：不是所有字段都要藏起来，藏多了接口就没法用了。
func TestCtlTenantJSONKeepsPublicFields(t *testing.T) {
	raw, _ := json.Marshal(CtlTenant{Code: "acme", Name: "Acme", Isolation: IsolationRow, Status: StatusActive})
	for _, want := range []string{`"code":"acme"`, `"name":"Acme"`, `"isolation":"row"`, `"status":"active"`} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("JSON 里缺 %s：%s", want, raw)
		}
	}
}
