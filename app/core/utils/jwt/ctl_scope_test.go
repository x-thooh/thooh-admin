package jwt

import "testing"

// 控制面 /ctl/tenant 的 List/Create 必须落在「平台运营」这一侧。
//
// 这条用例来自一次自查：isPlatformPath 原来只认 `/ctl/tenant/platform/`，于是
// List/Create 走了租户分支——任何租户用户的 token 都能通过，而 List 用的是
// Platform() 句柄，返回的是**所有**租户。
func TestControlPlanePathsArePlatformOnly(t *testing.T) {
	for _, path := range []string{
		"/ctl/tenant",
		"/ctl/tenant/",
		"/ctl/tenant/platform/login",
		"/ctl/anything/new",
	} {
		if !isPlatformPath(path) {
			t.Errorf("isPlatformPath(%q)=false：它会走租户分支，租户 token 能打进来", path)
		}
	}
}

// 正对照：租户接口不该被当成平台路径——反过来会把平台 token 放进业务数据。
func TestTenantPathsAreNotPlatform(t *testing.T) {
	for _, path := range []string{"/sys/user", "/meta/foo", "/", "/ctlx"} {
		if isPlatformPath(path) {
			t.Errorf("isPlatformPath(%q)=true：租户接口被当成控制面，平台 token 能读业务数据", path)
		}
	}
}
