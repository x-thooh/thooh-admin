package ui

import (
	"encoding/json"
	"regexp"
)

// fruleColumns 只取 tool_form.frule 里读得懂的字段：key/label/source。
// 元数据格式与 meta 层共用（T-59），但这里只做展示，不做读写。
type fruleColumn struct {
	Name   string `json:"name"`
	Label  string `json:"label"`
	Type   string `json:"type"`
	Source string `json:"source"`
}

func parseFields(frule string) []Field {
	var rule struct {
		Columns []fruleColumn `json:"columns"`
	}
	if err := json.Unmarshal([]byte(frule), &rule); err != nil {
		return []Field{}
	}
	out := make([]Field, 0, len(rule.Columns))
	for _, c := range rule.Columns {
		if !ident.MatchString(c.Name) {
			continue // 非法标识符的列不进契约：前端拿它当 key 去拼请求
		}
		label := c.Label
		if label == "" {
			label = c.Name
		}
		typ := c.Type
		if typ == "" {
			typ = "string"
		}
		out = append(out, Field{Key: c.Name, Label: label, Type: typ, Source: c.Source})
	}
	return out
}

var ident = regexp.MustCompile(`^[a-z_][a-z0-9_]{0,63}$`)
