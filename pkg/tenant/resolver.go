package tenant

import (
	"reflect"
	"sync"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/schema"
)

// 这一层是「row 策略」的落地：给带 tenant_id 列的 model 自动补
// `WHERE tenant_id = ?`，并在写入时自动填这一列。
//
// 为什么用 GORM 回调而不是逐条 SQL 手改：全仓有 150 处查询与写入，
// 手改一轮能过、第二轮必然漏——漏一处就是跨租户读写，而它在测试里通常看不出来。
// 回调只有一个判据（model 有没有 tenant_id 列），漏不了也绕不过去。
//
// 覆盖不到的是 Raw(...)：gorm 回调拿不到手写 SQL 的 FROM 子句，无法判断该不该加条件。
// 那些必须自己在 SQL 里写 tenant_id = ?（T-56 逐条核过）。
// installed 记住「这个连接池装过回调了」。
//
// 原来是一个 sync.Once：第一个池装过之后，schema/db 策略的**每租户池**再也装不上——
// 那些池上的写入不会填 tenant_id，行会落到库默认值 'default'。
var (
	installedMu sync.Mutex
	installed   = map[*gorm.DB]bool{}
)

func install(db *gorm.DB) {
	installedMu.Lock()
	done := installed[db]
	installed[db] = true
	installedMu.Unlock()
	if done {
		return
	}
	{
		// 查询：Model/Find/First/Take/count 都走 Query
		_ = db.Callback().Query().Before("gorm:query").Register("tenant:query", scopeQuery)
		// 更新与删除同样要限定，否则「改一条」变成「改所有租户的那一条」
		_ = db.Callback().Update().Before("gorm:update").Register("tenant:update", scopeQuery)
		_ = db.Callback().Delete().Before("gorm:delete").Register("tenant:delete", scopeQuery)
		// 写入：把租户填进去，调用方不用记得
		_ = db.Callback().Create().Before("gorm:create").Register("tenant:create", fillTenant)
	}
}

func tenanted(tx *gorm.DB) (string, bool) {
	if tx.Statement == nil {
		return "", false
	}
	tid, ok := FromContext(tx.Statement.Context)
	if !ok || tid == "" {
		return "", false
	}
	// 没有 tenant_id 列的表（平台资产）不限定：它们本来就跨租户
	if tx.Statement.Schema == nil {
		return "", false
	}
	if _, has := tx.Statement.Schema.FieldsByDBName["tenant_id"]; !has {
		return "", false
	}
	return tid, true
}

func scopeQuery(tx *gorm.DB) {
	tid, ok := tenanted(tx)
	if !ok {
		return
	}
	tx.Statement.AddClause(clause.Where{Exprs: []clause.Expression{
		clause.Eq{Column: clause.Column{Table: clause.CurrentTable, Name: "tenant_id"}, Value: tid},
	}})
}

func fillTenant(tx *gorm.DB) {
	tid, ok := tenanted(tx)
	if !ok {
		return
	}
	field := tx.Statement.Schema.LookUpField("tenant_id")
	if field == nil {
		return
	}
	// 批量写入时 ReflectValue 是**切片**：对它直接 Set 会 panic
	// （reflect: call of reflect.Value.Field on slice Value）。真实代码里
	// modules/sys/role 用 CreateInBatches 写关联表，走的就是这条路。
	rv := tx.Statement.ReflectValue
	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		for i := 0; i < rv.Len(); i++ {
			setTenantIfEmpty(tx, field, rv.Index(i), tid)
		}
	default:
		setTenantIfEmpty(tx, field, rv, tid)
	}
}

// setTenantIfEmpty 只在调用方没显式给租户时填。显式给了就不覆盖——
// 那条路是迁移与测试用的，覆盖会把它们写歪。
func setTenantIfEmpty(tx *gorm.DB, field *schema.Field, v reflect.Value, tid string) {
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return
	}
	if cur, _ := field.ValueOf(tx.Statement.Context, v); cur != nil {
		if s, _ := cur.(string); s != "" {
			return
		}
	}
	_ = field.Set(tx.Statement.Context, v, tid)
}
