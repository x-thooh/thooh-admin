package ui

import (
	"context"
	"fmt"
	"sort"

	apptenant "github.com/x-thooh/thooh-admin/pkg/tenant"
)

// SchemaVersion 是不兼容变更的判据：改形状就要加一版并留旧版一个周期（saas-platform §5）。
const SchemaVersion = 1

// Schema 是「前端按它渲染」的全部内容。四段固定：列表、表单、权限、字典。
type Schema struct {
	SchemaVersion int               `json:"schemaVersion"`
	Resource      string            `json:"resource"`
	List          ListSchema        `json:"list"`
	Form          FormSchema        `json:"form"`
	Perms         []string          `json:"perms"`
	Dicts         map[string][]Dict `json:"dicts"`
}

type ListSchema struct {
	Columns []Field `json:"columns"`
}

type FormSchema struct {
	Fields []Field `json:"fields"`
}

type Field struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
	Source   string `json:"source,omitempty"` // 字典代码：前端拿它去 Dicts 里取值
}

type Dict struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// resources 返回 19 个菜单资源（sys_menu 的 comp 是前端懒加载键，菜单是平台资产）。
//
// 菜单没有 tenant_id（D-42），所以这条查询不带租户条件是对的。
func resources(ctx context.Context) ([]string, error) {
	var rows []struct {
		Comp string
	}
	err := apptenant.Platform().WithContext(ctx).
		Raw("select distinct comp from sys_menu where avtag = 1 and comp is not null and comp <> '' order by comp").
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("查菜单资源失败：%w", err)
	}
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.Comp)
	}
	sort.Strings(out)
	return out, nil
}

// Build 按资源名拼出四段。
//
// 缺什么就是什么：没有 tool_form 行 → list/form 为空；没有匹配的权限规则 → perms 为空。
// 不编造默认列——前端按契约渲染，契约里没有的它就不该显示。
func Build(ctx context.Context, resource string) (Schema, error) {
	s := Schema{SchemaVersion: SchemaVersion, Resource: resource, Perms: []string{}, Dicts: map[string][]Dict{}}

	// list/form：来自元数据（tool_form.frule），与 T-59 的 meta 层同源
	var frule string
	_ = apptenant.DB(ctx).Raw(
		"select frule from tool_form where tenant_id = ? and name = ? and avtag = 1",
		apptenant.Current(ctx), resource).Scan(&frule).Error
	if frule != "" {
		fields := parseFields(frule)
		s.List.Columns = fields
		s.Form.Fields = fields
	}

	// perms：路由→权限码的映射，来自平台资产 sys_api_rule join sys_api
	var perms []struct {
		Perm string
	}
	_ = apptenant.Platform().WithContext(ctx).Raw(
		`select distinct a.perm from sys_api_rule r join sys_api a on a.id = r.apiid
		 where a.perm is not null and a.perm <> '' and r.path like ? order by a.perm`,
		"%"+resource+"%").Scan(&perms).Error
	for _, p := range perms {
		s.Perms = append(s.Perms, p.Perm)
	}
	sort.Strings(s.Perms)

	// dicts：表单里 source 指向的字典，各取一份
	for _, f := range s.Form.Fields {
		if f.Source == "" {
			continue
		}
		if _, ok := s.Dicts[f.Source]; ok {
			continue
		}
		var rows []struct {
			Daval string
			Dalab string
		}
		_ = apptenant.DB(ctx).Raw(
			`select d.daval, d.dalab from tool_dict_data d join tool_dict t on t.code = ?
			 where d.tenant_id = ? and d.dicid = t.id and d.avtag = 1 order by d.ornum`,
			f.Source, apptenant.Current(ctx)).Scan(&rows).Error
		list := make([]Dict, 0, len(rows))
		for _, r := range rows {
			list = append(list, Dict{Value: r.Daval, Label: r.Dalab})
		}
		s.Dicts[f.Source] = list
	}
	return s, nil
}
