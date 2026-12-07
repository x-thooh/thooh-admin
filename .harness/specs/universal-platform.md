# 万能后台能力矩阵

> 状态：**frozen v1 · 2026-11-20**。使用者就四项待决逐条裁决（见文末「裁决记录」）后冻结。
> **v2 增补 · 2026-12-05**：新增 A12/A13/A14/B5 四格（SaaS 化与插件化规划），四格均登记
> `not_applicable`，理由写在各格「判定」里，设计见 `saas-platform.md`。增补只加行、不改旧行——
> 旧行的「现状」仍以 2026-11-20 那次扫描为准。
> **这四格暂时进不了运行输出的「判不了」聚合**：那个聚合由各 scope 的 `WAITING` 声明驱动，
> 而 `scopes/platform.py` 已顶到 `BUDGET001` 的 300 行额度（加四行即 304 行报错）。
> 调大额度等于把新欠盖章，所以登记随 T-63（拆域）一起做；在那之前，这四格只在矩阵里可见。
> 冻结即承诺：格子集合是闭集，停机条件因此可判。变更只走下方「改格子」流程。
>
> 这个文件回答一个问题：**「万能的后台」到底哪几件事要做完，每件怎么判。**
> 它不是愿望清单。每格必须有判定方式，判定只有两种：
> `断言 <code>`（`make check` 真能报）或 `not_applicable + 理由`（判不了就说判不了，见硬规则 11）。
>
> 「现状」栏的数据来自 2026-11-20 对 commit `e95ce80` 的全量扫描，命令与命中数记在每格里。
> 数据会过期：格子重判时先重跑该格「复核命令」。

## 改格子

1. 加一格 = 先加一行（含判定方式），再在 `.harness/scripts/registry.py` 落断言。
2. 没有断言的格子只能登记 `not_applicable`，并写清「为什么这里判不了」。
3. 删一格要留痕：在 `.harness/memory/decisions.md` 写一条，说明为什么这不再是「万能后台」的一部分。

---

## A. 后端

| 格 | 能力 | 现状（2026-11-20 扫描） | 目标 | 判定 |
| --- | --- | --- | --- | --- |
| A1 | 模块插件一处声明 | 20 个 `router.go`、106 处路由注册；新增模块要改两处（建目录 + `app/admin/router.go` 里 import 与 `xxx.Init(e)`），漏一处**静默不存在**、编译照过 | 一处声明，注册表由 `make module-new` 写入 | `MOD001`–`MOD005`（已有，事后报）+ `make module-new` 写注册（落笔时拦，见 D-28）。**改判定留痕**：原计划预留一个新编号，实际不需要——「一处声明」由生成器保证，注册结果仍由 MOD001/MOD003 判 |
| A2 | 分层单向依赖 | `app/admin/model` 里 **0 个 import gin**（`grep -rl 'gin-gonic/gin' app/admin/model --include=*.go` 实跑）。**改数字留痕**：原文还写了「25 个文件」，那个数每加一个测试文件就漂一次，而它不是判据（判据是 0 个 import gin），T-65 加测试文件时被 `PLT002` 连报两次，故删去（2026-12-04 清）；`modules/auth`/`modules/pub` 反向依赖别的模块本体共 **8 条**（LAY002），已逐条盖章进 `.harness/accepted.json`（复查日期 2026-12-31），门禁里显示为 `WARN 基线内`；全仓无 `domain`/`application`/`infrastructure` 目录 | domain 零框架依赖；`gin.Context` 不出 api 层 | `platform` 域：`LAY001`（**ERROR**，2026-12-04 清到 0 并升档：把要用的值摘成参数传进 model——ip / User-Agent / userId / method / path；导出改收 `http.ResponseWriter`）、`LAY002`（ERROR）：模块 import 另一个含 api.go/service.go 的模块包。**改判定留痕**：原写 LAY001 判 ERROR，与实现不符——存量当场会把门禁打红，而账本首版必须为空（D-27）；清到 0 之后又升回 ERROR，棘轮只往一个方向转 |
| A3 | 权限粒度 | **路由级已落地（T-43 + T-47）**：`permGate` 按 `sys_api_rule(method, path)` join `sys_api.perm` 校验写请求，规则 75 行、可用一条 SQL 回答「这个接口要什么权限」；`grep -c 'Casbin\|Enforce('` = **0**（没有 Casbin，用的是自家门 + `GetMenuPermission`）；全仓返回 `gin.HandlerFunc` 的函数 **7 个**，**没有按钮级或数据级鉴权调用**；`modules/sys/menu/model.go` **无 perms 字段**。**改现状留痕**：原文写「只有 JWT 认证 + 路由存在性，没有按钮级/数据级鉴权」——那在 T-43 之前成立；T-43 加了路由级门，T-47 把规则搬到数据侧 | **按钮级权限**：`sys_menu` 加 perms 字段，handler 声明所需权限，一处声明式中间件校验。这是「万能后台」与「一堆能跑的 CRUD」的分界线 | 路由级：`app/core/routers/perm_test.go`（匹配算法 14 条 + 种子覆盖 17 条，直接读迁移脚本）。**按钮级 `not_applicable`**：判据依赖 `sys_menu.perms`，字段不存在——先在实现里落能力，再落断言 |
| A4 | 事务边界 | `grep -c 'Transaction('` = **1**（`SaveUser`：用户行 + sys_actor + 角色关联 + 岗位关联一个事务）；其余写链仍无显式事务 | application 层显式事务；跨表写入要么全成要么全不成 | `TXN001`（**ERROR**，2026-12-04 清到 0 并升档）：判的是「用 `defer`+`recover` 兜底补偿」这个代理形态，**不是**「该不该开事务」。**改判定留痕**：原文写「跨 3 张以上表的写链且无事务」，静态分析做不到（写多数走 gorm `Create`，表名不在语句里）；真判它要等 application 层事务落地 |
| A5 | 统一错误码 | `grep -c 'errors.Is\|errors.As'` = **0**；裸 `err.Error()` 透传 **0 处**（api 层、日志落点除外） | 统一错误码 + 链式包装，客户端不见裸 err | `ERR001`（**ERROR**）：api 层把 `err.Error()` 直接塞进返回。**2026-12-04 清到 0 并升档**（128 处收口成 `R.FailErr`/`R.FailParam`/`R.FailResult`，日志里的 `err.Error()` 不报——那是排查线索不是透传）；**改判定留痕**：原先 WARN，因为落地当天有 223 处存量、账本首版必须为空（D-27）。**本格仍只覆盖「裸透传」这一半**——「错误码是否统一、客户端能否按类型分支」没有断言，属于人判 |
| A6 | 外键先决行 | `sys_role_actor.aid`、`sys_post_actor.aid` 都有外键指向 `sys_actor(id)`（`thooh-go.sql:785` 是 `sys_role_actor`、`:722` 是 `sys_post_actor`；同族的 `:486` 属 `sys_group_actor`、`:53` 属 `demo_link_actor`）。**改行号留痕**：原写 `:486`，那是一张不是本格讨论对象的表，HEAD 原先只读不写这两张子表。角色侧已由 `4dd93b1` 补上先决行（`app/admin/model/system/sysRoles.go:239` 的 `INSERT INTO sys_actor … ON DUPLICATE KEY`）；**岗位侧 `sys_post_actor` 仍无同款保证**。**改现状留痕**：原文写「没有一处 INSERT」，与同句后半段自相矛盾——那条 INSERT 就是本轮补的 | 所有带外键的写链都要有先决行保证，且该保证只写一处 | `not_applicable`：Go 侧写入多数走 gorm `Create`，表名不出现在语句里，正则分不清「读这张表」与「写这张表」。**缺陷本身进看板**，不在这里假装能判 |
| A7 | 审计日志 | `mon_oper_log` 表与 `modules/mon/oper` model 存在；写入点未核 | 增删改全覆盖，含操作人/IP/耗时 | `not_applicable`：缺少「哪些写接口必须落审计」的登记表；登记表不定，判据就是猜 |
| A8 | 导入导出 | `app/admin/model/tools/excelize.go` 一处，只有用户导入；导出未见通用实现 | **不承诺**（2026-11-20 裁决） | `not_applicable`：只有一个真实导入需求，抽象要由第二个需求驱动。出现第二个导入时，把本格从 not_applicable 改成断言 |
| A9 | 代码生成 | 本轮前快照：无生成器。现在 `app/admin/router.go:29,77` 已埋两段 codegen 标记，`.harness/scripts/module_new.py` 已就位（复跑 `grep -c codegen:` 会得到非零，这是快照值） | `make module-new` 生成 `api.go`/`model.go`/`router.go` **三个**文件并写注册表；`service.go`/`vo.go` 不生成（标准 CRUD 用不上，需要时手写） | `CMD002`（target 必须进命令表）、`CMD003`（Makefile 引用的脚本必须在磁盘上）、`MOD006`（两段 codegen 标记块必须存在，否则生成器无处写注册）、`BLD003`（生成物要能编译）。**改判定留痕**：原写一个字母后缀的占位符编号（不可核验，HOOK007 现在会拦）与「五个文件」（与 `module_new.py` 实际产出不符），本轮一并订正 |
| A10 | OpenAPI 契约 | `docs/` 三份元数据（`docs.go`、`swagger.json`、`swagger.yaml`）+ 各 handler 的 `@Router` 注解 | 注解、三份元数据、实际路由三者一致 | `not_applicable`：注解只有 **10 条**、集中在 2 个文件（`modules/auth/api.go`、`modules/sys/user/api.go`），而模块有 20 个 `router.go`、106 处注册；`swagger.json` 的 `paths` 有 **8 条**。所以缺的不是「可比对的另一侧」，而是两件没有判据的事：① **覆盖率**——哪些 handler 必须有注解，口径未定；② **注解 ↔ 实际路由**的一致性比对未实现（注解里写的 path 与真实注册是否对得上）。元数据三方一致由 `STL001` 覆盖，那只是本格目标的一半。**改判定留痕**：原判据说的是「全仓没有注解、缺可核对的另一侧」——那是 `3ac4b79` 之前的旧事实，审计据此推翻；现改为上面的覆盖率口径理由 |
| A11 | 列表/分页约定 | `common/r/page.go` 已给出唯一形状（`PaginationQuery` / `PageData[T]` / `Paginate`）；`modules/` 下 16 个目录**全部**在用（16 处 `DefaultQuery("pageNum"` 与 16 处 `r.Paginate(` 的目录集合完全相等）；`app/admin/api` 仍是另一套（**12** 个文件用 `SearchTableDataParam`、**13** 个用 `gin.H`，同为该目录口径；`SearchTableDataParam` 在 `app/` 全量是 29 个文件，别混着读） | 保持 `modules/` 的统一形状；`app/admin/api` 的统一另作一件事 | `PAGE001`（`modules/` 的列表 handler 解析了 `pageNum` 却没用 `r.Paginate` = ERROR；现零命中）。**改判定留痕**：原文把本格判成「结构不存在」——与 `common/r/page.go` 相反，审计据此推翻；真实缺口是 `app/admin/api` 的第二套形状，不在本格 |
| A12 | 租户隔离 | **归属解析已落地（T-65），隔离仍未做**：`pkg/tenant` 给出「请求头 → 子域 → 默认租户」的解析（17 条用例），`sys_user` 已有 `tenant_id` 列（`20261208_tenant_user.up.sql`），登录查询开始按租户限定；但 `grep -rl "tenant.Resolver\|WithoutScope"` = **0**——**没有 resolver、没有越权入口、没有按策略分库**，隔离能力仍是零。判据仍为 `not_applicable`。**改判据留痕**：原文用 `grep -ril "tenant\|租户"` 计数，那条会随实现增长（T-65 加两个文件就从 3 变 5），量的是「提到过租户」而不是「有隔离」；现改为量 resolver 与越权入口；`sys_corp` 是公司档案不是隔离维度；所有业务 DB 访问走 `mysql.MysqlDb()` 全局句柄（**254 处、38 个文件**），没有可绑租户的入口 | 控制面 `ctl_*` + **租户级**策略字段（不是全局配置），三策略 `row`/`schema`/`db` 共用 `tenant.Resolver`；默认 `row` | `not_applicable`：能力不存在，判据依赖 resolver 与 `TenantID` 字段。设计见 `saas-platform.md` §3；断言候选在 §8，**未注册**，落能力当天才进 `registry.py`。**不假装能判**（硬规则 11） |
| A13 | 模块插件化 | **未落地**：20 个 `router.go`、106 处注册，注册要手改 `app/admin/router.go`（与 A1 同一事实）；`grep -ril "plugin\|插件"`（排除 `.go/`、`web/`）只命中 `.harness/` 内的文档 | `plugin.Manifest` + 三层加载器（`build`/`process`/`meta`）+ 租户级开关表 `ctl_tenant_plugin` | `not_applicable`：manifest 与加载器都不存在。设计见 `saas-platform.md` §4；断言候选在 §8，**未注册**。A1 的「一处声明」由本格兑现，不另开格 |
| A14 | UI 元数据契约 | **未落地**：无 schema 接口；元数据底子只有表与 CRUD（`tool_form`、`tool_code_field`、`tool_dict`，读取方是 `modules/tool/form/api.go`），没有「按元数据出页面形状」的出口 | `GET /api/ui/schema`：`list`/`form`/`perms`/`dicts` 四段 + `schemaVersion` + golden fixture | `not_applicable`：接口不存在。设计见 `saas-platform.md` §5；断言候选在 §8，**未注册** |

## B. 前端

| 格 | 能力 | 现状（2026-11-20 扫描） | 目标 | 判定 |
| --- | --- | --- | --- | --- |
| B1 | 前端产物可追溯 | `web/` 只有构建产物（`admin/`、`mobile/`、`mobile_old/`、`template/`）；git 全历史 **0 个 `.vue` / `package.json`**；无 `.map`。T-42 已证实源码三处不可得 | **产物即契约 + 版本戳**（2026-11-20 裁决）：`web/` 里写一份版本戳，记录构建源 commit 与构建时间；源码仓将来可选，不阻塞本仓 | `not_applicable`：`web/` 产物侧还没有版本戳文件，判据的前提物缺失。版本戳文件与判它的那条断言同一天上线 |
| B2 | 菜单 ↔ 产物模块 | `T-42` 已 done：浏览器实测 **25 个**菜单点开报 `Cannot find module`（T-42 的 detail 同时记「14 个有产物」；它自己写的「28 个菜单」与 14+25 对不上，本格只引可复现的 25）；已按授权从 dump 摘掉 23 条菜单，`sys_menu` **42 → 19** 行（`git show bb38a50^:thooh-go.sql | grep -c 'INSERT INTO `sys_menu`'` = 42，现为 19；删 23 条对得上）。**改数字留痕**：先前那个起始行数把测试实例里软删、新建的行也算进去了；仓库自己的 `.harness/deliverables/browser-test/final/api-and-crud.txt:25` 早已订正为「以 dump 行数为准」，本格现按该口径 | 每个 `sys_menu` 行要么指向真实产物键，要么不存在 | 新域 `MENU001`：`sys_menu.component` 的每个懒加载键必须在 `web/admin/static/js` 里命中 |
| B3 | 死产物 | `web/mobile_old/` 只出现在 `app/core/routers/routers.go:87` 一行**被注释掉**的 `AddFromFiles("mobile_old", …)` 里；`r.Static` 挂载表里没有它。**改现状留痕**：原文写「没有对应项」，grep 得到 1 处命中，措辞不准 | 未挂载的产物目录被删或登记用途 | `STL007`（WARN）：`web/` 下没被任何 `r.Static()` 覆盖、**且没在 `.harness/specs/web-artifacts.json` 里逐条写理由保留**的目录。登记了但目录已消失也报。**改判定留痕**：原写「= WARN，逐个登记」——漏了保留清单这个豁免条件，实际 `mobile_old`/`template` 已登记，所以现在不报 |
| B4 | 静态资产挂载 | `app/core/routers/routers.go:48-51` 挂 4 条：`/profile`→`./static/images`、`/admin`→`./web/admin`、`/static`→`./web/mobile/static`、`/favicon.ico`→`./web/admin/favicon.ico`。`./static/images` **不在仓库里**，这是正确状态：gin 的 `Context.SaveUploadedFile` 内部有 `os.MkdirAll(filepath.Dir(dst), 0750)`，首次上传就把目录建出来（`app/admin/api/tools/upload_dir_test.go` 钉住） | 构建产物必须在；运行时上传目录必须不在（且不被 git 跟踪） | `STL006`（**ERROR**）：挂载目标分两类——构建产物缺失 = 真死路由；运行时目录（`RUNTIME_DIRS` 显式登记）缺失不报，被 git 跟踪才报。**改判定留痕**：原文判 WARN 且对所有挂载点一律报「这条路由是死的」——2026-12-05 查明那句是假的（gin 会建目录），一条说谎的断言比没有断言更坏，故按两类拆开并把真死升 ERROR |
| B5 | 前端按 schema 渲染 | **判不了**：`web/` 只有构建产物，git 全历史 0 个 `.vue`（见 B1） | 前端按 A14 的契约渲染，不硬编码列与表单 | `not_applicable`：渲染一致性的判据在前端源码里，源码不在本仓。契约侧的形状由 A14 判；这条不许写成「通过」 |

## C. 部署

| 格 | 能力 | 现状（2026-11-20 扫描） | 目标 | 判定 |
| --- | --- | --- | --- | --- |
| C1 | 一键起整套 | `docker-compose.yml` 三件（`webapp`、`mysql:8.0`、`redis:7-alpine`）+ `thooh-mysql` 卷；`Dockerfile` 在镜像内编译，客户机只需 docker | 保持 | `make up` 可跑；`check` 不覆盖。**改判定留痕**：原文只写「暂 not_applicable」而脚本输出里没有它——自相矛盾。现登记进 `platform.py` 的 `WAITING`，运行输出的「判不了」段里能查到 |
| C2 | 迁移可控 | `cmd/migrate` 只 `AutoMigrate` 3 张表（`SysGroup`、`SysGroupCate`、`SysGroupActor`）；服务启动不再改表 | 全表迁移 + up/down 可逆 | `MIG001`（ERROR）：`TableName()` 声明的表必须在 `thooh-go.sql` 里有 `CREATE TABLE`。**本格只覆盖「表存不存在」这一半**——「up/down 可逆」没有断言（`cmd/migrate` 用的是 `AutoMigrate`，不产出 down），`migrate` 覆盖面见 `T-45`；**改判定留痕**：原文还写「不在 migrate 清单」——实现没比 migrate，那个缺口登记在看板 `T-45`，不在这条断言里 |
| C3 | dump 口径 | 磁盘唯一 dump 是 `thooh-go.sql`；`admin/AGENTS.md:12` 却写「进 `vben-go.sql` 的样例表」——**指向不存在的文件**。→ **本轮已订正**：`ENT009` 上线即抓到两处入口的这个引用，均已改为 `thooh-go.sql` | 文档提到的文件必须存在 | 新域 `ENT009`（AGENTS.md 里出现的 `.sql`/脚本文件名必须存在）。这是本轮扫描发现的**真缺陷**，不是假设 |
| C4 | GOPATH 不泄漏 | 仓库根出现 `.go/`（`./.go/pkg/mod/google.golang.org/protobuf@v1.30.0/`）。`.gitignore` 的 `.*` 挡住了入库，但目录本身违反「GOPATH 钉在仓库外」 | 仓库内出现 `.go/` 即报警 | `PLT001`（WARN）。**改格子留痕**：原计划落在 `build` 域——但 `build` 是慢域，`make check` 会跳过它，泄漏在提交时根本不可见。改落 `platform`，因为它跑在快域。见 `decisions.md` D-27 |

## D. 文档

| 格 | 能力 | 现状（2026-11-20 扫描） | 目标 | 判定 |
| --- | --- | --- | --- | --- |
| D1 | swagger 三份一致 | `docs/docs.go`、`docs/swagger.json`、`docs/swagger.yaml` 都在 | 三份元数据与注解同步 | `STL001`（已有）——**改判定留痕**：原写 `STL002`，把「index.html 静态引用」当成了「swagger 三方一致」 |
| D2 | 入口地图 ↔ 磁盘 | 根 `AGENTS.md` 的目录地图与磁盘双向比对 | 保持 | `ENT002`（已有） |
| D3 | 规则 ↔ 断言对照 | `.harness/specs/standards.md` 的「规则 ↔ 断言」对照表；`INDEX.md` 报「没有断言兜着的规则：没有」 | 每条硬规则指向已注册域 | `HOOK001`–`HOOK005`（已有） |
| D4 | 提交信息 | `commit-msg` 钩子在 `.harness/git-hooks/` 里存在，但 `.git/hooks/` **未安装**（`make init` 才会装），所以落笔时实际没有门。→ **本轮已装**：`core.hooksPath` = `.harness/git-hooks`，`HOOK006` 不再报 | 钩子已装机，落笔即拦 | `HOOK006`（WARN）：判 `.git/config` 的 `core.hooksPath` 有没有指向 `.harness/git-hooks`。**改判定留痕**：原文写「两目录文件不一致 = ERROR」——实现读的是 `hooksPath`；判 WARN 因为新克隆天生没装钩子，判 ERROR 会让干净检出永远红 |

---

## 复核命令（每个数字的出处）

「现状」列的数字都由下列命令产出。换个写法会得到不同的数（是否含 `admin/`、`--include`
的范围），所以出处写死在这里：**改数字先改这里**，第三方向下复制即可复现。

```bash
find modules admin -name router.go | wc -l                                   # 20   A1 模块 router.go
grep -rhoE '\b[A-Za-z_]\w*\.(GET|POST|PUT|DELETE|PATCH|Any)\(' modules admin --include=router.go | wc -l  # 106  A1 注册点
grep -rl 'gin-gonic/gin' app/admin/model --include=*.go | wc -l              # 0    A2 import gin
grep -rn 'err\.Error()' --include=*.go app modules | grep -E 'api\.go|/api/' | grep -v 'log\.\|lolog\.\|LoginInfoAdd\|fmt\.' | wc -l  # 0    A5 裸透传
grep -oE 'CREATE TABLE `[^`]+`' thooh-go.sql | sort -u | wc -l               # 42   C2 dump 表
grep -oE '&[a-z]+\.[A-Za-z]+\{\}' cmd/migrate/main.go | wc -l              # 32   C2 migrate 表（默认档 3 + 全量清单）
grep -c 'INSERT INTO `sys_menu`' thooh-go.sql                                # 19   B2 菜单行
grep -rhoE '"\./[A-Za-z0-9_/-]+/index"' web/admin/static/js | sort -u | wc -l   # 19   B2 产物键
grep -c 'r.Static(' app/core/routers/routers.go                              # 4    B4 挂载点
grep -c 'CREATE TABLE' thooh-go.sql                                           # 42   A12 dump 表
grep -rn "mysql.MysqlDb()" --include=*.go app modules common cmd | wc -l     # 254  A12 全局句柄调用
grep -rl "mysql.MysqlDb()" --include=*.go app modules common cmd | wc -l     # 38   A12 涉及文件
grep -rl "tenant.Resolver\|WithoutScope" --include=*.go app modules pkg | wc -l   # 0    A12 隔离逻辑（resolver 与越权入口）
```

---


| 编号 | 问题 | 裁决 | 落到哪一格 | 记下的代价 |
| --- | --- | --- | --- | --- |
| D-1 | 权限做到按钮级还是登记不提？ | **做按钮级** | A3 → 新断言（随该能力落地时定编号，现为 `not_applicable`） | 改 `sys_menu` 表与 20 个模块的 handler，回归面覆盖全部写接口 |
| D-2 | 通用导入导出承诺不承诺？ | **不承诺** | A8 → `not_applicable` | 将来真出现第二个导入需求时，这一格要从零补，含错误行回传 |
| D-3 | 列表/分页要不要统一？ | **统一** | A11 → `PAGE001`（已落地，零命中） | 改各模块入参与响应，一次性回归；不统一的代价是 codegen 契约退化成「生成器 + N 个例外」 |
| D-4 | 前端源码归属 | **产物即契约 + 版本戳** | B1 → 新断言（随版本戳上线时定编号，现为 `not_applicable`） | 页面内容无源码可审、无 `.map` 可追；只能靠版本戳把产物对回构建源 commit |

## 本轮扫描的额外结论

- **T-9 的阻塞理由已过期**：看板写「`main.go` 里 `r.Static()`」，实际在 `app/core/routers/routers.go:45`，且该任务自己的 detail 已写明「挂载点实为 routers.go:45，不在 main.go」。标题与 detail 矛盾，收尾时按 `STATE003`（`done` 必须带可核验证据、`blocked` 必须写等什么）的口径订正。
- **`.git/hooks/` 未装**：硬规则说「提交时钩子跑同一套判据」，实际没跑。真实缺口，已登记 D4。
- **岗位侧外键缺口**：A6 里 `sys_post_actor` 与角色侧同构，本轮未修（一次只做一类改动），留给 A6 的断言把两处一起绑住。
