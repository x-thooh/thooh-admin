package routers

import "testing"

// 配额映射写错的话，配额静默失效——而「失效」与「没超」长得一样。
func TestQuotaOfMapsRealRoutes(t *testing.T) {
	cases := []struct {
		method, path, kind string
		delta              int64
	}{
		{"POST", "/sys/user", "users", 1},
		{"POST", "/common/upload", "storage", 0},
		{"POST", "/common/uploads", "storage", 0},
		{"GET", "/sys/user", "", 0},
		{"POST", "/sys/role", "", 0},
	}
	for _, c := range cases {
		kind, delta := quotaOf(c.method, c.path)
		if kind != c.kind || delta != c.delta {
			t.Errorf("quotaOf(%s %s) = (%q,%d)，期望 (%q,%d)", c.method, c.path, kind, delta, c.kind, c.delta)
		}
	}
}
