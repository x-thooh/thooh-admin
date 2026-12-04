package user

import (
	"strings"
)

// InvalidField 是「请求本身不合法」的结构化原因：Field 点名哪个字段，Msg 是**给客户端看的**文案。
//
// 为什么不直接返回裸 error 让 api 层 err.Error() 出站：那正是 ERR001 拦的形态——客户端拿到的
// 是一串没人审过的错误文本，改一处措辞就可能让前端的提示静默失效。这里的 Msg 是设计出来的
// 契约文案，Error() 只是给日志用。
type InvalidField struct {
	Field string
	Msg   string
}

func (e *InvalidField) Error() string { return e.Msg }

// ValidateForCreate 校验创建用户的最小必填集，返回第一条不满足的原因（*InvalidField）。
//
// 为什么这三项：dump 里 sys_user.username 是唯一键（空串只能存在一行，第二行直接 1452），
// password 是登录的唯一依据（空散列 = 谁都登不进也谁都改不了），orgid 是数据范围与权限树的根
// （空部门 = 这个用户看不见任何数据，但接口返回成功，看着像建成了）。
//
// 放在 model 层而不是 api 层，是因为它是**业务约束**（哪几个字段构成一个可用账号），
// 与「从哪个协议解析来的」无关；api 层只负责把 Msg 翻译成响应。
// 判据边界：只判「有没有」，不判「格式对不对」（邮箱/手机号格式与口令强度是另一层，
// 现在既没有格式约定也没有强度约定，加进来就是猜）。
func ValidateForCreate(u SysUser) error {
	switch {
	case strings.TrimSpace(u.Username) == "":
		return &InvalidField{Field: "username", Msg: "username 必填：它是登录账号，也是 sys_user 的唯一键"}
	case strings.TrimSpace(u.Password) == "":
		return &InvalidField{Field: "password", Msg: "password 必填：空口令建出来的账号谁都登不进"}
	case strings.TrimSpace(u.Orgid) == "":
		return &InvalidField{Field: "orgid", Msg: "orgid 必填：空部门建出来的账号看不见任何数据"}
	}
	return nil
}
