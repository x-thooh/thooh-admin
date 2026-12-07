# SaaS 化与插件化方案（规划稿）

> 状态：**plan v1 · 2026-12-05**。本轮**只出规划，不含实现**（使用者裁决）。
> 四个决策的出处：`memory/decisions.md` D-35（三种隔离都支持）、D-36（三种插件形态都支持）、
> D-37（UI 走后端元数据契约）、D-38（本轮只出规划）。
> 本文与 `universal-platform.md` 的关系：矩阵是「万能后台哪几件事要做完、每件怎么判」的闭集，
> 本文是矩阵新增 A12–A14 三格的设计与阶段划分。能力落地时回矩阵改「现状」与「判定」，
> **不在这里另立一份现状**——两份现状必然漂移。

## 1. 结论先行

三件事不是并列的，有硬顺序：**控制面是隔离的前置**（租户是谁、用哪种隔离，得先有地方存），
**插件基座是 SaaS 的前置**（租户级开关要一个可枚举的插件清单），
**UI 契约是元数据插件的前置**（元数据产出的页面要有统一形状才谈得上「支持 UI 库」）。

三个「都支持」不是三套并行实现，各是**一个契约 + 多个策略**：

| 维度 | 统一契约 | 策略 | 契约错了的后果 |
| --- | --- | --- | --- |
| 租户隔离 | `tenant.Resolver`：给 ctx 里的租户返回已绑定的 `*gorm.DB` | `row` / `schema` / `db` | 所有 DB 访问都经过它，它错 = 全站越权 |
| 插件 | `plugin.Manifest` + `ctl_tenant_plugin` 开关表 | `build` / `process` / `meta` | manifest 是兼容面，改它要按契约变更走 |
| UI | `GET /api/ui/schema` 的响应形状 | 无策略（一种形状） | 前端源码不在本仓，形状只能靠 golden fixture 钉住 |

## 2. 控制面 / 数据面

一份部署里两层，物理上可以同库：

| 层 | 存什么 | 隔离 | 谁能读 |
| --- | --- | --- | --- |
| 控制面 `ctl_*` | 租户、套餐、配额、订阅、插件开关、租户级 DSN | 永远行级（表少、跨租户查询是常态） | 平台运营 + 租户自身只读自己那行 |
| 数据面 `sys_*`/`tool_*`/`mon_*`/`demo_*` | 全部业务数据 | 按 `ctl_tenant.isolation` 分派 | 只能经 resolver |

`sys_corp` 是**公司档案**，不是隔离维度——它现在被当成「组织信息」用，别拿它当租户。
新增租户表另起 `ctl_` 前缀，避免和业务表混在一个命名空间里被判成同一类。

历史残留（别当成已有能力）：`modules/pub/vo.go:16` 有一个活着的 `Tenid` 字段，
`modules/mon/login/model.go:10` 与 `modules/mon/oper/model.go:10` 的同一字段被注释掉了。
三处都没有任何隔离逻辑：既没有写入方，也没有查询条件。改造时先删它们，
而不是接着用——一个叫租户的字段不等于租户隔离。

## 3. 隔离三策略

策略是**租户级字段**（`ctl_tenant.isolation`），不是全局配置。这是本节唯一真正的设计决策：
一份部署要同时服务行级小客户与独库大客户，否则「三种都支持」退化成「三种部署」。

| 策略 | 表结构 | 连接 | 迁移 | 适用 | 代价 |
| --- | --- | --- | --- | --- | --- |
| `row` | 共享表，每张业务表加 `tenant_id`，复合索引 `(tenant_id, id)` | 一个连接池 | 跑一次 | 默认档，绝大多数租户 | 漏一处 scope 就是越权；42 张表要 expand-contract 两阶段 |
| `schema` | 同实例、每租户一个 schema | 每租户一个 `*gorm.DB`（DSN 带 dbname） | 按租户跑 N 次 | 隔离强于行级、不想管多实例 | 连接池数 = 租户数；`USE` 是连接级状态，不能共用池 |
| `db` | 每租户独立实例 | DSN 存控制面，按需建池 + 空闲回收 | 按租户跑 N 次 | 强合规、独享资源 | 运维面最大：备份、监控、版本漂移各一套 |

接口形状（三者共用，`ctx` 里取租户，拿不到就报错而不是回落主库）：

```go
// pkg/tenant：resolver 是所有业务 DB 访问的唯一入口
type Resolver interface {
    For(ctx context.Context) (*gorm.DB, error) // 已绑定租户，调用方不再拼 WHERE
}
```

三条硬约束：

1. **不许回落**。ctx 里没有租户 → 返回错误，不返回主库句柄。回落是越权的默认路径。
2. **绕过要登记**。平台运营的跨租户查询走 `tenant.WithoutScope()`，每个调用点登记在
   `.harness/specs/tenant-bypass.json`（理由 + 负责人 + 复查日期），口径同 `accepted.json`。
3. **迁移按策略分派**。`make migrate` 只跑控制面；数据面走 `make migrate-tenant TENANT=<id>`，
   由策略决定是 ALTER 一次还是 N 次。

真实成本（不是估计）：`mysql.MysqlDb()` 全仓 **254 处、38 个文件**。这 254 处必须收敛到
resolver，收敛之前 `row` 策略等于没做——所以 `TEN002` 判的是「绕过 resolver 的全局句柄调用」，
不是「表里有没有 tenant_id」。

## 4. 插件三层

三层不是并列选项，是**同一份 manifest 的三个加载器**。租户能开哪一层由套餐决定。

| 层 | 加载器 | 代码在哪 | 生效时机 | 适用 |
| --- | --- | --- | --- | --- |
| `build` | 编译期注册表 | 仓内 `modules/<name>/plugin.go` | 启动 | 平台自有功能（把现有 20 个模块改造成这种） |
| `process` | 独立进程 + HTTP 契约 | 仓外二进制 | 启动/重启 | 第三方、需要独立资源或语言无关 |
| `meta` | 元数据驱动 | 表里（`tool_form`/`tool_code_field`） | 运行中 | 客户自助配表单/列表，不写代码 |

共享契约：

```go
type Manifest struct {
    Name    string   // 必须与目录名一致（PLG001 判）
    Version string   // 语义化；与宿主 API 版本比对，不兼容就拒绝加载
    Kind    Kind     // build | process | meta
    Deps    []string // 依赖的其它插件名，启动时拓扑排序
    Routes  []Route  // method + path + 所需权限
    Migrate []string // SQL 文件名，按序执行，可重入
    Config  []Field  // 租户可覆盖的配置项
}
```

`process` 为什么不用 `plugin.Open`：Go 的 `plugin` 包要求插件与宿主**完全相同的工具链与依赖构建**，
不支持 Windows，且**无法卸载**。这三点决定了它做不了「租户级开关」与「热更新」——
所以进程外是唯一能满足 SaaS 语义的形态；`plugin.Open` 若要留，只作内部同构建场景的旁路。

`meta` 层已有的底子：`tool_form`、`tool_code_field`、`tool_dict` 三张表 + 一个 CRUD 模块
（`modules/tool/form/api.go`）。缺的是「按元数据生成路由」这一步，不是表。

## 5. UI 元数据契约

```text
GET /api/ui/schema?resource=<key>   →   {
  schemaVersion: 1,
  resource: "sys_user",
  list:   { columns:[{key,label,type,width,sortable}], filters:[...], actions:[...] },
  form:   { fields:[{key,type,label,required,rules,options,source}], layout:[[key,...]] },
  perms:  ["sys:user:add", ...],
  dicts:  { "sys_user_sex": [{value,label}] }
}
```

来源：`tool_form` / `tool_code_field`（字段与布局）、`tool_dict`（字典）、`sys_menu`（权限键）、
`sys_api_rule`（接口权限）。

三条约束：

1. **版本化**。`schemaVersion` 是契约版本，前端按它分支；不兼容变更 = 升版本 + 保留旧版一个周期。
2. **可缓存、可失效**。Redis 缓存，元数据写操作后按 `resource` 失效（旁路缓存必须定义失效策略）。
3. **有 golden fixture**。`tests/ui-schema/` 下每个 resource 一份期望 JSON，`UIS001` 比对。

边界（诚实说明）：**前端渲染一致性判不了**——`web/` 只有构建产物，源码不在本仓（矩阵 B1）。
所以 A14 只判「契约的形状稳定」，B5 登记 `not_applicable`。

## 6. SaaS 基本功能清单

| # | 功能 | 现状 | 判定方式 |
| --- | --- | --- | --- |
| S1 | 租户生命周期（开户/暂停/恢复/注销） | 无 | 落能力后 `TEN005`：状态机闭集 + 注销走软删 + 冷静期 |
| S2 | 租户识别（子域 / header / JWT claim） | 无；`jwt.Gate()` 只验签 | 落能力后 `TEN006`：三种来源的优先级表被单测覆盖 |
| S3 | 套餐与配额（用户数/存储/QPS/插件数） | 无 | 落能力后 `TEN007`：每个限额有读取方，超限行为二选一写死 |
| S4 | 计量与计费 | 无 | `not_applicable`：支付网关不在本仓，本轮不承诺；只留用量事件表（追加不可变） |
| S5 | 租户内身份（用户/组织/角色/岗位） | 有，但无租户维度 | `TEN001`：登记表内的 model 必须有 `TenantID` |
| S6 | 平台运营后台（跨租户只读 + 租户操作） | 无 | `TEN003`：`WithoutScope()` 调用点必须登记 |
| S7 | 租户级配置覆盖 | `sys_config` 有表，无租户列 | `TEN001` 覆盖到它；`sys_config` 的列名不一致由 T-1 单独处理 |
| S8 | 租户级审计与数据导出 | `mon_oper_log` 有表，写入点未核（A7） | 随 A7 一起：先定「哪些写接口必须落审计」的登记表 |
| S9 | 租户级插件开关 | 无 | `PLG003`：`ctl_tenant_plugin` 的每行指向已注册 manifest |
| S10 | 租户级域名与品牌 | 无 | `not_applicable`：无第二个真实需求，按 A8 口径不承诺 |

## 7. 阶段与停机条件

一个阶段一棵任务树、一类改动、一次提交。上一阶段停机条件不成立不进下一阶段。

| 阶段 | 内容 | 停机条件（可核验） | 看板 |
| --- | --- | --- | --- |
| P0 | 本规划 | 本文 + 矩阵三格 + 看板登记，`make check` 0 ERROR | T-55 |
| P1 | 控制面骨架 + `row` 策略 + 租户识别中间件 | 两个租户各建一个用户，A 读不到 B；`TEN001`/`TEN002` 上线 | T-56 |
| P2 | `schema` / `db` 策略 + 按租户迁移 | 同实例三种租户各 CRUD 一遍通过；`make migrate-tenant` 幂等 | T-57 |
| P3 | 插件基座（manifest + 注册表 + 租户开关） | 现有 20 个模块全部走注册表，`app/admin/router.go` 不再手写 import；`PLG001`/`PLG003` | T-58 |
| P4 | `meta` 层：元数据生成 CRUD 路由 | 一个 `tool_form` 资源在不改代码的前提下可增删改查 | T-59 |
| P5 | `process` 层：子进程契约 + 生命周期 | 一个仓外插件能被启用/停用，进程起停可观测 | T-60 |
| P6 | UI 元数据契约 + golden fixture | `GET /api/ui/schema` 对 19 个菜单资源全部返回，`UIS001` 通过 | T-61 |
| P7 | 配额与计量 | 超限行为可复现；用量事件表只追加 | T-62 |

顺序理由：P1 不做，P2 的三种策略没有租户可绑；P3 不做，P6 的 19 个资源没有统一的形状来源；
P4/P5 依赖 P3 的 manifest。

## 8. 断言候选（落能力时进 registry.py）

| 编号 | 域 | 档 | 判据 | 上线时机 |
| --- | --- | --- | --- | --- |
| `TEN001` | platform | ERROR | `TENANT_TABLES` 登记表内的 model 必须有 `TenantID` 字段 | P1 |
| `TEN002` | platform | ERROR | `app/`、`modules/` 下不得直接调用 `mysql.MysqlDb()`（必须走 resolver） | P1 |
| `TEN003` | platform | ERROR | `tenant.WithoutScope()` 调用点必须在 `tenant-bypass.json` 逐条登记 | P1 |
| `TEN005` | platform | ERROR | 租户状态只能取闭集，注销必须软删 + 冷静期字段非空 | P1 |
| `PLG001` | modules | ERROR | manifest 的 `Name` 与目录名一致且不重复 | P3 |
| `PLG002` | modules | ERROR | 注册表里的插件 manifest 必须有非空 `Migrate`（可空但需显式 `Migrate: nil` 注释） | P3 |
| `PLG003` | platform | ERROR | `ctl_tenant_plugin` 每行指向已注册 manifest | P3 |
| `UIS001` | platform | ERROR | schema 响应与 `tests/ui-schema/*.json` golden fixture 一致 | P6 |

未落能力之前，A12–A14 三格在矩阵里登记 `not_applicable` + 理由，**不假装能判**（硬规则 11）。

## 9. 放弃与代价

| 放弃的东西 | 为什么 | 代价 |
| --- | --- | --- |
| `plugin.Open` 作为主路径 | 同工具链、无 Windows、无法卸载，做不了租户级开关 | 进程插件要多一层 HTTP 契约与生命周期管理 |
| 跨策略的统一 SQL 审计 | 三种策略的物理位置不同，审计只能在 resolver 层做 | 出问题先看 resolver 日志，再下钻到具体库 |
| 前端渲染一致性断言 | 源码不在本仓（B1 已裁定「产物即契约」） | 契约侧能钉住形状，钉不住渲染 |
| 计费与支付 | 网关不在本仓 | 只留用量事件表，接网关是下一件事 |

总代价一句话：**三种隔离 = 三套迁移路径，三种插件 = 三种故障模式**。统一契约把差异关在
resolver 与 loader 两个文件里，这是「都支持」能成立的前提；一旦策略判断散落到业务代码，
「都支持」就变成「都不对」。

## 10. 复核命令（本文数字的出处）

```bash
grep -c 'CREATE TABLE' thooh-go.sql                                    # 42  dump 表
grep -rn "mysql.MysqlDb()" --include=*.go app modules common cmd | wc -l   # 254 全局句柄调用
grep -rl "mysql.MysqlDb()" --include=*.go app modules common cmd | wc -l   # 38  涉及文件
find modules admin -name router.go | wc -l                            # 20  模块 router
grep -rhoE '\b[A-Za-z_]\w*\.(GET|POST|PUT|DELETE|PATCH|Any)\(' modules admin --include=router.go | wc -l  # 106 注册点
grep -c 'INSERT INTO `sys_menu`' thooh-go.sql                          # 19  菜单行
grep -ril "tenant\|租户" --include=*.go app modules common pkg | wc -l  # 3    租户残留（1 活字段 + 2 注释）
```
