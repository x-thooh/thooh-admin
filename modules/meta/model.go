package meta

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"

	apptenant "github.com/x-thooh/thooh-admin/pkg/tenant"
)

// FormRule 是 tool_form.frule 里的那段 JSON：一个「资源」长什么样。
//
// 元数据插件（D-36 的 meta 层）的全部内容就是它——加一个资源不改代码，
// 往 tool_form 里插一行就够了。
type FormRule struct {
	Table   string   `json:"table"`   // 目标表名
	Key     string   `json:"key"`     // 主键列名，空则按 id
	Columns []Column `json:"columns"` // 允许读写的列（白名单）
}

type Column struct {
	Name string `json:"name"`
	Type string `json:"type"` // string / int / bool / datetime
}

// 表名与列名拼进 SQL，必须自己校验。值一律走占位符，这里管的是**标识符**。
var ident = regexp.MustCompile(`^[a-z_][a-z0-9_]{0,63}$`)

func (r FormRule) validate() error {
	if !ident.MatchString(r.Table) {
		return fmt.Errorf("表名 %q 不是合法标识符：frule.table 只允许 [a-z_][a-z0-9_]", r.Table)
	}
	if r.Key == "" {
		r.Key = "id"
	}
	if !ident.MatchString(r.Key) {
		return fmt.Errorf("主键名 %q 不是合法标识符", r.Key)
	}
	if len(r.Columns) == 0 {
		return fmt.Errorf("frule.columns 是空的：没有列白名单就不该开读写")
	}
	for _, c := range r.Columns {
		if !ident.MatchString(c.Name) {
			return fmt.Errorf("列名 %q 不是合法标识符", c.Name)
		}
	}
	return nil
}

// Load 按资源名取元数据。表本身是租户数据，所以走 tenant.DB(ctx)。
func Load(ctx context.Context, resource string) (FormRule, error) {
	var raw string
	err := apptenant.DB(ctx).Raw(
		"select frule from tool_form where tenant_id = ? and name = ? and avtag = 1",
		apptenant.Current(ctx), resource).Scan(&raw).Error
	if err != nil {
		return FormRule{}, fmt.Errorf("查资源 %q 的元数据失败：%w", resource, err)
	}
	if raw == "" {
		return FormRule{}, fmt.Errorf("资源 %q 不存在（或没有 frule）", resource)
	}
	var rule FormRule
	if err := json.Unmarshal([]byte(raw), &rule); err != nil {
		return FormRule{}, fmt.Errorf("资源 %q 的 frule 不是合法 JSON：%w", resource, err)
	}
	if err := rule.validate(); err != nil {
		return FormRule{}, fmt.Errorf("资源 %q 的元数据不可用：%w", resource, err)
	}
	if rule.Key == "" {
		rule.Key = "id"
	}
	return rule, nil
}
