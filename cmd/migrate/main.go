// migrate 显式执行表结构迁移。服务启动不再改表，升级前手动跑 make migrate。
//
// 两档清单不是懒：AutoMigrate 对**存量表**改列类型有丢数据风险，而索引与约束的表达力不如手写
// SQL。所以默认仍是「只跑 group 三张」（与之前行为一致，升级路径上的人不会因为一次 make migrate
// 就被改了 28 张表），全量要显式 `-all`。README 第 56 行说的「升级前先跑 make migrate」指的
// 就是默认那档——这句话以前是假的（只覆盖 3 张），现在两档都写在 README 里。
//
// allTables 是显式清单：一张表一个 model，重复表名的多套 model 取一套。为什么不反射扫描—
// AutoMigrate 要具体类型，而「哪些包算 model」没有可判的约定。清单会漂，所以配了断言
// `MIG002`：每个 model 声明的 TableName 必须能在本文件的清单里找到，漏一张当场报。
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	singlec "github.com/x-thooh/thooh-admin/admin/demo/single/cate"
	single "github.com/x-thooh/thooh-admin/admin/demo/single/main"
	"github.com/x-thooh/thooh-admin/app/admin/model/monitor"
	"github.com/x-thooh/thooh-admin/app/admin/model/tools"
	"github.com/x-thooh/thooh-admin/common/config"
	lolog "github.com/x-thooh/thooh-admin/modules/mon/login"
	oplog "github.com/x-thooh/thooh-admin/modules/mon/oper"
	"github.com/x-thooh/thooh-admin/modules/sys/actor"
	"github.com/x-thooh/thooh-admin/modules/sys/api"
	sysapi "github.com/x-thooh/thooh-admin/modules/sys/api"
	syscfg "github.com/x-thooh/thooh-admin/modules/sys/config"
	"github.com/x-thooh/thooh-admin/modules/sys/group"
	"github.com/x-thooh/thooh-admin/modules/sys/groupc"
	"github.com/x-thooh/thooh-admin/modules/sys/menu"
	"github.com/x-thooh/thooh-admin/modules/sys/notice"
	"github.com/x-thooh/thooh-admin/modules/sys/org"
	"github.com/x-thooh/thooh-admin/modules/sys/post"
	"github.com/x-thooh/thooh-admin/modules/sys/role"
	"github.com/x-thooh/thooh-admin/modules/sys/user"
	ctltenant "github.com/x-thooh/thooh-admin/modules/tenant"
	dictd "github.com/x-thooh/thooh-admin/modules/tool/dict/data"
	dictmain "github.com/x-thooh/thooh-admin/modules/tool/dict/main"
	"github.com/x-thooh/thooh-admin/modules/tool/form"
	"github.com/x-thooh/thooh-admin/modules/tool/num"
	"github.com/x-thooh/thooh-admin/pkg/mysql"
	"github.com/x-thooh/thooh-admin/pkg/tenant"
)

var configFile = flag.String("f", "./config.yaml", "配置文件路径")
var all = flag.Bool("all", false, "全量迁移：dump 里有 model 的每一张表都过一遍 AutoMigrate")
var rules = flag.String("rules", "", "只跑手写 SQL 迁移：up（建表+种子）或 down（回滚）")
var sqlSpec = flag.String("sql", "", "跑任意手写 SQL 迁移：<文件名前缀>:<up|down>，例如 tenant_user:up")
var tenantCode = flag.String("tenant", "", "只迁移某个租户：按它的隔离策略连到对应的池，跑全量 AutoMigrate")

// defaultTables 是 make migrate 的默认覆盖面：group 三张。
var defaultTables = []any{
	&group.SysGroup{},
	&groupc.SysGroupCate{},
	&group.SysGroupActor{},
}

// allTables 覆盖 thooh-go.sql 里每一个有 model 的表（28 张）。
// 同一张表有多个 model 时只取一个：两套 model 指向同一张表，AutoMigrate 结论相同。
var allTables = []any{
	// group（默认那三张也在其中）
	&group.SysGroup{}, &groupc.SysGroupCate{}, &group.SysGroupActor{},
	// sys_*
	&actor.SysActor{}, &api.SysApi{}, &syscfg.SysConfig{},
	&menu.SysMenu{}, &notice.SysNotice{}, &org.SysOrg{},
	&post.SysPost{}, &post.SysPostActor{}, &role.SysRole{},
	&role.SysRoleActor{}, &role.SysRoleMenu{}, &role.SysRoleApi{},
	&user.SysUser{},
	// mon_*
	&lolog.MonLoginLog{}, &oplog.MonOperLog{}, &monitor.SysJob{}, &monitor.SysJobLog{},
	// tool_*
	&dictmain.ToolDict{}, &dictd.ToolDictData{}, &form.ToolForm{}, &num.ToolNum{},
	&tools.GenTable{}, &tools.GenTableColumn{},
	// demo_*
	&singlec.DemoSingleCate{}, &single.DemoSingle{},
	// 权限规则（T-47）：表结构由手写 SQL 给，这里只是让 AutoMigrate 也认识它
	&sysapi.SysApiRule{},
	// 控制面租户表（T-56）：同上，结构与种子走 20261210_ctl_tenant.up.sql
	&ctltenant.CtlTenant{}, &ctltenant.CtlPlatformUser{}, &ctltenant.CtlTenantPlugin{},
}

// runSQLMigration 跑 cmd/migrate/sql/ 下手写 SQL：<name>.up.sql 建表/改表 + 种子，<name>.down.sql 回滚。
//
// 为什么手写 SQL 而不是 AutoMigrate：有唯一键、默认值与注释的表 AutoMigrate 表达不了；
// 而「up 与 down 成对」这件事必须存在（AGENTS 硬规则：不可逆操作先给回滚）。
// 语句按行尾分号切：这些文件里没有存储过程，也没有分号出现在字符串里的情况。
func runSQLMigration(name, direction string) error {
	if direction != "up" && direction != "down" {
		return fmt.Errorf("未知方向 %q：只认 up / down", direction)
	}
	files, err := filepath.Glob(filepath.Join("cmd", "migrate", "sql", "*"+name+"."+direction+".sql"))
	if err != nil || len(files) != 1 {
		return fmt.Errorf("找不到唯一的 %s %s 脚本（%d 个）", name, direction, len(files))
	}
	body, err := os.ReadFile(files[0])
	if err != nil {
		return err
	}
	db := mysql.MysqlDb()
	applied := 0
	for _, stmt := range splitStatements(string(body)) {
		if err := db.Exec(stmt).Error; err != nil {
			return fmt.Errorf("%s 第 %d 条失败：%w", files[0], applied+1, err)
		}
		applied++
	}
	fmt.Printf("SQL 迁移完成：%s（%d 条语句）\n", files[0], applied)
	return nil
}

// splitStatements 按行尾分号切语句，丢掉纯注释与空行。
func splitStatements(body string) []string {
	var out []string
	var cur strings.Builder
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "--") {
			continue
		}
		cur.WriteString(line)
		cur.WriteString("\n")
		if strings.HasSuffix(trimmed, ";") {
			out = append(out, strings.TrimSpace(cur.String()))
			cur.Reset()
		}
	}
	if rest := strings.TrimSpace(cur.String()); rest != "" {
		out = append(out, rest)
	}
	return out
}

func main() {
	flag.Parse()
	config.InitAppConfig(*configFile)

	if *rules != "" {
		if err := runSQLMigration("sys_api_rule", *rules); err != nil {
			fmt.Fprintf(os.Stderr, "SQL 迁移失败：%v\n", err)
			os.Exit(1)
		}
		return
	}

	if *tenantCode != "" {
		db, err := tenant.ForTenant(context.Background(), *tenantCode)
		if err != nil {
			fmt.Fprintf(os.Stderr, "按租户迁移失败：%v\n", err)
			os.Exit(1)
		}
		if err := db.AutoMigrate(allTables...); err != nil {
			fmt.Fprintf(os.Stderr, "按租户迁移失败：%v\n", err)
			os.Exit(1)
		}
		fmt.Printf("租户 %s 迁移完成：%d 张表\n", *tenantCode, len(allTables))
		return
	}

	if *sqlSpec != "" {
		name, direction, ok := strings.Cut(*sqlSpec, ":")
		if !ok || name == "" {
			fmt.Fprintf(os.Stderr, "-sql 要写成 <文件名前缀>:<up|down>，拿到的是 %q\n", *sqlSpec)
			os.Exit(2)
		}
		if err := runSQLMigration(name, direction); err != nil {
			fmt.Fprintf(os.Stderr, "SQL 迁移失败：%v\n", err)
			os.Exit(1)
		}
		return
	}

	tables := defaultTables
	scope := "sys_group / sys_group_cate / sys_group_actor（默认档）"
	if *all {
		tables = allTables
		scope = fmt.Sprintf("全量 %d 张表", len(allTables))
	}
	if err := mysql.MysqlDb().AutoMigrate(tables...); err != nil {
		fmt.Fprintf(os.Stderr, "迁移失败：%v\n", err)
		os.Exit(1)
	}
	fmt.Printf("迁移完成：%s\n", scope)
}
