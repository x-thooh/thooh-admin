package tenant

import (
	"strings"
	"testing"
)

// 开户路径必须调 ValidCode：租户码会拼进 schema 策略的 DSN（库名）。
//
// 危险值不是「格式难看」，而是能把连接参数改掉——`acme?allowAllFiles=true`
// 拼进 Sprintf 之后改的是 mysql 驱动解析出来的选项。
func TestValidCodeRejectsDsnInjection(t *testing.T) {
	for _, bad := range []string{
		"", "ACME", "acme?allowAllFiles=true", "x@tcp(evil:3306)/y",
		"acme space", "acme/../x", "acme;drop", strings.Repeat("a", MaxLen+1),
	} {
		if ValidCode(bad) {
			t.Errorf("ValidCode(%q)=true：这个值能拼进 DSN 或库名", bad)
		}
	}
}

func TestValidCodeAcceptsNormalCodes(t *testing.T) {
	for _, ok := range []string{"acme", "t-65", "a1", "0", "default", "system"} {
		if !ValidCode(ok) {
			t.Errorf("ValidCode(%q)=false：正常租户码被拒了", ok)
		}
	}
}
