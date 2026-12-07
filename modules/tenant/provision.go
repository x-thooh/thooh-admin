package tenant

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	utils2 "github.com/x-thooh/thooh-admin/app/core/utils"
	apptenant "github.com/x-thooh/thooh-admin/pkg/tenant"
)

// Provision 给一个租户开好「能用」的最小环境：根组织、岗位、参与者、超管用户、
// 超级管理员角色，以及超管的全量接口授权。
//
// 三条硬要求（saas-rollout.md §13.4）：
//  1. 幂等：重复开户不产生重复角色/组织。判据是「这个租户已经有 admin 用户」。
//  2. 单事务：半开完的租户比开不出来的更难查。
//  3. 可审计：开户动作由调用方写 mon_oper_log（带 tenant_id）。
//
// 为什么用裸 SQL 而不是各模块的 model：modules/tenant 一旦 import modules/sys/user、
// modules/sys/role，就触发 LAY002（模块之间不许引对方本体），而这条断言是钉住的。
// Provision 开户：自己开一个事务。
func Provision(ctx context.Context, t CtlTenant) error {
	ctx = apptenant.WithContext(ctx, t.Code)
	return provisionOn(apptenant.DB(ctx), ctx, t)
}

// ProvisionTx 在调用方给的事务里开户。
//
// 事务由调用方给的理由：row 策略下控制面行（ctl_tenant）与租户数据在**同一个库**，
// 开户必须「一次成或一次不成」（saas-rollout §13.4 第 2 条）。分开写的话，
// Provision 失败会留下一条 status=active 但什么都干不了的租户行。
func ProvisionTx(tx *gorm.DB, ctx context.Context, t CtlTenant) error {
	return provisionOn(tx, ctx, t)
}

func provisionOn(db *gorm.DB, ctx context.Context, t CtlTenant) error {
	ctx = apptenant.WithContext(ctx, t.Code)

	// 幂等判据放在事务外先查一次：这个租户已经开过就什么都不做。
	//
	// tenant_id 必须**显式**写进条件：用 db.Table("sys_user") 时 Statement.Schema 是 nil，
	// 租户回调判不出该不该加条件，于是这个 count 数的是全库的 admin——默认租户里就有一个，
	// 于是每一次开户都在这里提前 return nil，一行都没开出去。
	// 回调不是万能的：拿不到 schema 的地方必须自己写租户条件。
	var n int64
	if err := db.Raw("select count(*) from sys_user where tenant_id = ? and username = ?",
		t.Code, "admin").Scan(&n).Error; err != nil {
		return fmt.Errorf("开户前查 %q 的 admin 失败：%w", t.Code, err)
	}
	if n > 0 {
		return nil
	}

	// 初始口令：与「导入用户」同一条口径——读 sys_config 的 sys.user.initPassword，
	// 读不到就 123456。不在这里发明第二个默认值。
	initPwd := "123456"
	var cfgPwd string
	if err := db.Raw("select keval from sys_config where tenant_id = ? and kenam = ?",
		t.Code, "sys.user.initPassword").Scan(&cfgPwd).Error; err == nil && cfgPwd != "" {
		initPwd = cfgPwd
	}
	pwdHash, hashErr := utils2.PasswordHash(initPwd)
	if hashErr != nil {
		return fmt.Errorf("开户 %q：初始口令散列失败：%w", t.Code, hashErr)
	}

	// 字典与配置从默认租户复制一份：不复制的话，新租户的每个下拉框都是空的
	// （tool_dict_data 为空），验证码开关这类配置也读不到值——现象是「能登录，
	// 但界面上所有下拉都是空白」。
	//
	// 读用 Platform()：tx 带租户 ctx，回调会给读语句加上 tenant_id = 新租户 的条件，
	// 那样读不到 default 的行。写仍在事务里，原子性不丢。
	seedBase := apptenant.Platform()
	seedOffset := time.Now().UnixNano()

	return db.Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		orgId := "org-" + t.Code
		postId := "post-" + t.Code
		actorId := "act-" + t.Code
		userId := "u-" + t.Code
		roleId := now.UnixNano() / 1000

		steps := []struct {
			what string
			sql  string
			args []any
		}{
			{"根组织", "INSERT INTO sys_org (id,name,pid,tier,avtag,crtim,tenant_id) VALUES (?,?,?,?,?,?,?)",
				[]any{orgId, t.Name, "", "_" + orgId + "_", 1, now, t.Code}},
			{"默认岗位", "INSERT INTO sys_post (id,name,orgid,tier,avtag,crtim,tenant_id) VALUES (?,?,?,?,?,?,?)",
				[]any{postId, "默认岗位", orgId, "_" + orgId + "_", 1, now, t.Code}},
			{"参与者", "INSERT INTO sys_actor (id,name,type,tenant_id) VALUES (?,?,?,?)",
				[]any{actorId, "管理员", 1, t.Code}},
			// 超管必须带一个能用的口令散列：不带的话开户「成功」，但这个租户谁
			// 都登不进去——PasswordVerify("", hash) 永远 false。
			{"超管用户", "INSERT INTO sys_user (id,username,name,orgid,avtag,password,crtim,tenant_id) VALUES (?,?,?,?,?,?,?,?)",
				[]any{userId, "admin", "管理员", orgId, 1, pwdHash, now, t.Code}},
			{"超级管理员角色", "INSERT INTO sys_role (id,name,scope,type,avtag,crtim,tenant_id) VALUES (?,?,?,?,?,?,?)",
				[]any{roleId, "超级管理员", "1", 1, 1, now, t.Code}},
			{"角色绑参与者", "INSERT INTO sys_role_actor (rid,aid,tenant_id) VALUES (?,?,?)",
				[]any{roleId, actorId, t.Code}},
			{"岗位绑参与者", "INSERT INTO sys_post_actor (pid,aid,tenant_id) VALUES (?,?,?)",
				[]any{postId, actorId, t.Code}},
		}
		for _, s := range steps {
			if err := tx.Exec(s.sql, s.args...).Error; err != nil {
				return fmt.Errorf("开户 %q：%s 失败：%w", t.Code, s.what, err)
			}
		}

		// 超管全量授权：sys_api 是平台资产（D-42），跨租户读它是对的；写回 sys_role_api 时带租户
		if err := tx.Exec(
			"INSERT INTO sys_role_api (rid,aid,tenant_id) SELECT ?, id, ? FROM sys_api", roleId, t.Code,
		).Error; err != nil {
			return fmt.Errorf("开户 %q：超管授权失败：%w", t.Code, err)
		}

		// 把本租户的超管登记到控制面（T-68 的判据来源）。
		//
		// 不写这一步的后果：IsTenantOwner 读 ctl_tenant.owner_id，新租户里它是 NULL，
		// 于是这个租户的 admin 在系统眼里**不是超管**——删用户、改角色、看全部数据
		// 这些「只有超管能做」的操作全部被拒，而现象是「开户成功但什么都干不了」。
		if err := tx.Exec(
			"UPDATE ctl_tenant SET owner_id = ? WHERE code = ?", userId, t.Code,
		).Error; err != nil {
			return fmt.Errorf("开户 %q：登记超管失败：%w", t.Code, err)
		}

		// 字典与配置：从 default 复制一份，id 重新分配（主键是 bigint，不重分配会撞）
		if err := copySeeds(tx, seedBase, t.Code, seedOffset); err != nil {
			return fmt.Errorf("开户 %q：复制字典与配置失败：%w", t.Code, err)
		}
		return nil
	})
}

// seedSpec 描述一张「新租户要自带一份」的表：从哪个租户复制、哪些列、哪列是主键。
type seedSpec struct {
	table string
	cols  []string
	where string
	// remap 把某个列里的旧 id 换成本次分配的新 id（dict_data.dicid -> tool_dict 的新 id）
	remap string
}

var seeds = []seedSpec{
	{table: "tool_dict", where: "tenant_id = ?",
		cols: []string{"id", "avtag", "catid", "code", "crtim", "name", "notes", "ornum", "uptim", "tenant_id"}},
	{table: "tool_dict_data", where: "dicid = ? and tenant_id = ?", remap: "dicid",
		cols: []string{"id", "avtag", "crtim", "dalab", "daval", "detag", "dicid", "notes", "ornum", "shsty", "uptim", "tenant_id"}},
	{table: "sys_config", where: "tenant_id = ?",
		cols: []string{"id", "avtag", "crtim", "intag", "kenam", "keval", "name", "notes", "ornum", "uptim", "tenant_id"}},
}

// copySeeds 把 seedFrom 租户的字典与配置复制给 code。
//
// 值一律走占位符，列名来自上面那张白名单（不是用户输入）。
func copySeeds(tx *gorm.DB, seedFrom *gorm.DB, code string, offset int64) error {
	const base = "default"

	// 先清掉这个租户已有的种子再复制：复制本身必须幂等。
	//
	// 幂等的第一道闸是「这个租户已有 admin 就跳过」，但那道闸挡不住「admin 被删了再开一次」
	// ——实测就撞上了：第二次开户把字典从 3/19/3 复制成 6/38/6。
	// 只靠上游判据做幂等，等于把正确性寄托在调用顺序上。
	for _, spec := range seeds {
		if err := tx.Exec("delete from "+spec.table+" where tenant_id = ?", code).Error; err != nil {
			return fmt.Errorf("清 %s 旧种子失败：%w", spec.table, err)
		}
	}

	// id 只有一个来源：next()。早期版本另用 offset+i 预计算字典分类的 id，与 next()
	// 从同一个 offset 起递增，两套号段重叠——dicid 于是指向错的分类或悬空，
	// 而只数行数的用例看不出来（行数对，引用全错）。
	next := func() int64 {
		offset++
		return offset
	}

	// 字典分类：复制的同时记下旧 id -> 新 id，供 dicid 改写
	var dictOld []int64
	{
		var rows []map[string]any
		if err := seedFrom.Raw("select id from tool_dict where tenant_id = ?", base).Scan(&rows).Error; err != nil {
			return fmt.Errorf("读字典分类失败：%w", err)
		}
		for _, r := range rows {
			if id, ok := toInt64(r["id"]); ok {
				dictOld = append(dictOld, id)
			}
		}
	}
	dictNew := make([]int64, len(dictOld))
	for i := range dictNew {
		dictNew[i] = next()
	}
	idMap := map[int64]int64{}
	for i, old := range dictOld {
		idMap[old] = dictNew[i]
	}

	for _, spec := range seeds {
		switch spec.table {
		case "tool_dict":
			if err := copyTableIDs(tx, seedFrom, spec, base, code, dictNew, nil); err != nil {
				return err
			}
		case "tool_dict_data":
			// 每个分类单独复制：dicid 要换成新 id
			for oldId, newId := range idMap {
				if err := copyTable(tx, seedFrom, spec, oldId, code, next, map[int64]int64{oldId: newId}); err != nil {
					return err
				}
			}
		case "sys_config":
			if err := copyTable(tx, seedFrom, spec, base, code, next, nil); err != nil {
				return err
			}
		}
	}
	return nil
}

// copyTableIDs 与 copyTable 相同，但 id 由调用方给定（字典分类要先定 id 再改 dicid）。
func copyTableIDs(tx *gorm.DB, seedFrom *gorm.DB, spec seedSpec, key any, code string, ids []int64, remap map[int64]int64) error {
	return copyRows(tx, seedFrom, spec, key, code, func(i int) int64 { return ids[i] }, remap)
}

// copyTable 复制一张表。key 是 spec.where 的第一个参数（租户码或旧 dicid）。
func copyTable(tx *gorm.DB, seedFrom *gorm.DB, spec seedSpec, key any, code string, next func() int64, remap map[int64]int64) error {
	i := -1
	return copyRows(tx, seedFrom, spec, key, code, func(int) int64 { i++; return next() }, remap)
}

func copyRows(tx *gorm.DB, seedFrom *gorm.DB, spec seedSpec, key any, code string, idAt func(int) int64, remap map[int64]int64) error {
	args := []any{key}
	if spec.remap != "" {
		args = append(args, "default")
	}
	var rows []map[string]any
	if err := seedFrom.Raw("select "+joinCols(spec.cols)+" from "+spec.table+" where "+spec.where, args...).Scan(&rows).Error; err != nil {
		return fmt.Errorf("读 %s 失败：%w", spec.table, err)
	}
	marks := "?" + strings.Repeat(",?", len(spec.cols)-1)
	for ri, row := range rows {
		vals := make([]any, 0, len(spec.cols))
		for _, c := range spec.cols {
			v := row[c]
			switch {
			case c == "id":
				v = idAt(ri)
			case c == "tenant_id":
				v = code
			case spec.remap != "" && c == spec.remap:
				if old, ok := toInt64(row[c]); ok {
					if nv, ok := remap[old]; ok {
						v = nv
					}
				}
			}
			vals = append(vals, v)
		}
		if err := tx.Exec("insert into "+spec.table+" ("+joinCols(spec.cols)+") values ("+marks+")", vals...).Error; err != nil {
			return fmt.Errorf("写 %s 失败：%w", spec.table, err)
		}
	}
	return nil
}

func joinCols(cols []string) string { return strings.Join(cols, ",") }

// toInt64 把驱动回来的各种数值类型收成 int64。
func toInt64(v any) (int64, bool) {
	switch n := v.(type) {
	case int64:
		return n, true
	case int:
		return int64(n), true
	case uint64:
		return int64(n), true
	case []byte:
		var out int64
		if _, err := fmt.Sscan(string(n), &out); err == nil {
			return out, true
		}
	}
	return 0, false
}
