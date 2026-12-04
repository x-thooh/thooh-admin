package user

import (
	"errors"
	"testing"
)

// TestValidateForCreate 钉住 T-46 的契约：空 JSON 体（`{}`）绑定成功之后必须被拦下。
// 三个必填项各一条，外加「只填空格」与「填齐了」两种边界——只判空串会把 " " 放过去。
func TestValidateForCreate(t *testing.T) {
	cases := []struct {
		name  string
		user  SysUser
		field string // 期望点名的字段；空 = 应当通过
	}{
		{"空请求体：三项全缺", SysUser{}, "username"},
		{"只填了 username", SysUser{Username: "u1"}, "password"},
		{"缺 orgid", SysUser{Username: "u1", Password: "p"}, "orgid"},
		{"只填空格等于没填", SysUser{Username: "  ", Password: "p", Orgid: "o1"}, "username"},
		{"三项齐了", SysUser{Username: "u1", Password: "p", Orgid: "o1"}, ""},
	}
	for _, c := range cases {
		err := ValidateForCreate(c.user)
		if c.field == "" {
			if err != nil {
				t.Errorf("%s：应当通过，却报 %v", c.name, err)
			}
			continue
		}
		var invalid *InvalidField
		if !errors.As(err, &invalid) {
			t.Errorf("%s：期望 *InvalidField，拿到 %T（%v）", c.name, err, err)
			continue
		}
		if invalid.Field != c.field {
			t.Errorf("%s：点名 %q，期望 %q", c.name, invalid.Field, c.field)
		}
		if invalid.Msg == "" {
			t.Errorf("%s：Msg 为空——客户端会收到一句空话", c.name)
		}
	}
}
