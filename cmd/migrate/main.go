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
	"flag"
	"fmt"
	"os"

	singlec "github.com/x-thooh/thooh-admin/admin/demo/single/cate"
	single "github.com/x-thooh/thooh-admin/admin/demo/single/main"
	"github.com/x-thooh/thooh-admin/app/admin/model/monitor"
	"github.com/x-thooh/thooh-admin/app/admin/model/tools"
	"github.com/x-thooh/thooh-admin/common/config"
	lolog "github.com/x-thooh/thooh-admin/modules/mon/login"
	oplog "github.com/x-thooh/thooh-admin/modules/mon/oper"
	"github.com/x-thooh/thooh-admin/modules/sys/actor"
	"github.com/x-thooh/thooh-admin/modules/sys/api"
	syscfg "github.com/x-thooh/thooh-admin/modules/sys/config"
	"github.com/x-thooh/thooh-admin/modules/sys/group"
	"github.com/x-thooh/thooh-admin/modules/sys/groupc"
	"github.com/x-thooh/thooh-admin/modules/sys/menu"
	"github.com/x-thooh/thooh-admin/modules/sys/notice"
	"github.com/x-thooh/thooh-admin/modules/sys/org"
	"github.com/x-thooh/thooh-admin/modules/sys/post"
	"github.com/x-thooh/thooh-admin/modules/sys/role"
	"github.com/x-thooh/thooh-admin/modules/sys/user"
	dictd "github.com/x-thooh/thooh-admin/modules/tool/dict/data"
	dictmain "github.com/x-thooh/thooh-admin/modules/tool/dict/main"
	"github.com/x-thooh/thooh-admin/modules/tool/form"
	"github.com/x-thooh/thooh-admin/modules/tool/num"
	"github.com/x-thooh/thooh-admin/pkg/mysql"
)

var configFile = flag.String("f", "./config.yaml", "配置文件路径")
var all = flag.Bool("all", false, "全量迁移：dump 里有 model 的每一张表都过一遍 AutoMigrate")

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
}

func main() {
	flag.Parse()
	config.InitAppConfig(*configFile)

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
