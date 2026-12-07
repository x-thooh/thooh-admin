package meta

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/x-thooh/thooh-admin/app/core/utils/R"
	"github.com/x-thooh/thooh-admin/common/r"
	apptenant "github.com/x-thooh/thooh-admin/pkg/tenant"
)

// 这一组 handler 是「元数据驱动」的全部实现：按 tool_form.frule 决定读写哪张表、哪些列。
//
// 两条硬约束：
//  1. 走 tenant.DB(ctx) 与 tenant.Current(ctx)——与手写模块同一条路径，
//     否则元数据资源会成为绕过租户隔离的后门。
//  2. 表名与列名只能来自 frule 的白名单（model.go 里校验过标识符），值一律占位符。

const defaultLimit = 20

func cols(rule FormRule) []string {
	out := make([]string, 0, len(rule.Columns))
	for _, c := range rule.Columns {
		out = append(out, c.Name)
	}
	return out
}

// pick 从请求体里挑出白名单内的列与值。白名单外的键直接忽略——
// 这不是宽容，是「元数据说什么就是什么」：frule 没写的列不该被写进去。
func pick(rule FormRule, body map[string]any) ([]string, []any) {
	var names []string
	var values []any
	for _, c := range rule.Columns {
		v, ok := body[c.Name]
		if !ok {
			continue
		}
		names = append(names, c.Name)
		values = append(values, v)
	}
	return names, values
}

func List(c *gin.Context) {
	resource := c.Param("resource")
	rule, err := Load(c.Request.Context(), resource)
	if err != nil {
		R.FailErr(c, err)
		return
	}
	limit := defaultLimit
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 200 {
			limit = n
		}
	}
	sql := "select " + strings.Join(cols(rule), ",") + " from " + rule.Table +
		" where tenant_id = ? order by " + rule.Key + " limit " + strconv.Itoa(limit)
	var rows []map[string]any
	if err := apptenant.DB(c.Request.Context()).Raw(sql, apptenant.Current(c.Request.Context())).Scan(&rows).Error; err != nil {
		R.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, r.Ok(rows))
}

func Get(c *gin.Context) {
	resource := c.Param("resource")
	rule, err := Load(c.Request.Context(), resource)
	if err != nil {
		R.FailErr(c, err)
		return
	}
	var row map[string]any
	sql := "select " + strings.Join(cols(rule), ",") + " from " + rule.Table +
		" where tenant_id = ? and " + rule.Key + " = ?"
	if err := apptenant.DB(c.Request.Context()).Raw(sql, apptenant.Current(c.Request.Context()), c.Param("id")).Scan(&row).Error; err != nil {
		R.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, r.Ok(row))
}

func Create(c *gin.Context) {
	resource := c.Param("resource")
	rule, err := Load(c.Request.Context(), resource)
	if err != nil {
		R.FailErr(c, err)
		return
	}
	var body map[string]any
	if err := c.ShouldBindJSON(&body); err != nil {
		R.FailParam(c, err)
		return
	}
	names, values := pick(rule, body)
	if len(names) == 0 {
		R.FailParam(c, errNoColumn)
		return
	}
	// tenant_id 不由调用方给：它来自请求上下文，写歪了就是跨租户写
	colsAll := append([]string{"tenant_id"}, names...)
	marks := strings.TrimSuffix(strings.Repeat("?,", len(colsAll)), ",")
	args := append([]any{apptenant.Current(c.Request.Context())}, values...)
	sql := "insert into " + rule.Table + " (" + strings.Join(colsAll, ",") + ") values (" + marks + ")"
	if err := apptenant.DB(c.Request.Context()).Exec(sql, args...).Error; err != nil {
		R.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, r.Ok(gin.H{"ok": true}))
}

func Update(c *gin.Context) {
	resource := c.Param("resource")
	rule, err := Load(c.Request.Context(), resource)
	if err != nil {
		R.FailErr(c, err)
		return
	}
	var body map[string]any
	if err := c.ShouldBindJSON(&body); err != nil {
		R.FailParam(c, err)
		return
	}
	names, values := pick(rule, body)
	if len(names) == 0 {
		R.FailParam(c, errNoColumn)
		return
	}
	sets := make([]string, 0, len(names))
	for _, n := range names {
		sets = append(sets, n+" = ?")
	}
	args := append(values, apptenant.Current(c.Request.Context()), c.Param("id"))
	sql := "update " + rule.Table + " set " + strings.Join(sets, ",") +
		" where tenant_id = ? and " + rule.Key + " = ?"
	if err := apptenant.DB(c.Request.Context()).Exec(sql, args...).Error; err != nil {
		R.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, r.Ok(gin.H{"ok": true}))
}

func Delete(c *gin.Context) {
	resource := c.Param("resource")
	rule, err := Load(c.Request.Context(), resource)
	if err != nil {
		R.FailErr(c, err)
		return
	}
	sql := "delete from " + rule.Table + " where tenant_id = ? and " + rule.Key + " = ?"
	if err := apptenant.DB(c.Request.Context()).Exec(sql, apptenant.Current(c.Request.Context()), c.Param("id")).Error; err != nil {
		R.FailErr(c, err)
		return
	}
	c.JSON(http.StatusOK, r.Ok(gin.H{"ok": true}))
}
