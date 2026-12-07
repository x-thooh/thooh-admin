package tenant

import (
	"context"
	"errors"
	"testing"
)

func TestContextRoundTrip(t *testing.T) {
	ctx := WithContext(context.Background(), "acme")
	id, ok := FromContext(ctx)
	if !ok || id != "acme" {
		t.Fatalf("往返后拿到 %q, %v；期望 acme, true", id, ok)
	}
}

func TestFromContextMissing(t *testing.T) {
	cases := []struct {
		name string
		ctx  context.Context
	}{
		{"nil ctx", nil},
		{"空 ctx", context.Background()},
		{"放了空字符串", WithContext(context.Background(), "")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if id, ok := FromContext(c.ctx); ok || id != "" {
				t.Fatalf("拿到 %q, %v；期望空值 + false", id, ok)
			}
		})
	}
}

// ErrNoTenant 必须能被 errors.Is 认出来：调用方与测试都靠它判断「是不是没给租户」。
func TestErrNoTenantIdentity(t *testing.T) {
	if !errors.Is(ErrNoTenant, ErrNoTenant) {
		t.Fatal("ErrNoTenant 认不出自己")
	}
	if ErrNoTenant.Error() == "" {
		t.Fatal("ErrNoTenant 没有消息：排查时看不到原因")
	}
}
