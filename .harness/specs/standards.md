# 规范：规则 ↔ 断言对照表

这是 `AGENTS.md`「硬规则」的执行侧台账：一条规则要么有断言，要么写明「无断言」+ 强度来源。
要么有断言要么没人守——写「应该」而没人检查，等于没写。

阈值与路径都在 `.harness/config.json`（单一来源），本文件不重复数字。

## 已注册的域

| 域 | 管什么 | 快/慢 | 文件 |
| --- | --- | --- | --- |
| `entry` | 入口文件、目录地图、派生索引 | 快 | `scripts/scopes/entry.py` |
| `cmd` | 命令表 ↔ Makefile target ↔ 脚本文件三方对账 | 快 | `scripts/scopes/cmd.py` |
| `workflow` | 流程层：flow.json 的阶段/门径/转移 ↔ Makefile，skills 声明 ↔ 磁盘双向，契约六问 | 快 | `scripts/scopes/workflow.py` |
| `commit` | 提交信息：一件事、动宾短语、不并列。钩子判 ERROR，本域判 HEAD 为 WARN | 快 | `scripts/scopes/commit.py` |
| `hooks` | 每个域的 `PLAN`/`REFLECT` 与 scopes/ 源码逐条对账 | 快 | `scripts/scopes/hooks.py` |
| `budget` | 工具层按角色的行数额度 | 快 | `scripts/scopes/budget.py` |
| `modules` | 功能模块 ↔ `app/admin/router.go` 双向对账 | 快 | `scripts/scopes/modules.py` |
| `platform` | 后端契约线：分层（LAY）、错误透传（ERR）、事务欠账代理（TXN）、GOPATH 泄漏（PLT）；产物侧引用：挂载点存在（STL006）、死产物与保留清单（STL007）、菜单↔产物键（MENU001）。产物三条曾单独成域，因为新建域名让 pyright 的包解析一直失败（见提交 310ff11），已并回本域；code 前缀随出生地保留 | 快 | `scripts/scopes/platform.py` |
| `secret` | 凭据入库、弱默认、本地覆盖文件 | 快 | `scripts/scopes/secret.py` |
| `stale` | swagger 三方一致、web 产物引用、生成物时效 | 快 | `scripts/scopes/stale.py` |
| `git` | 直接 `git -C` 的调用要么摘掉钩子环境（env=gitenv.clean()），要么注明目标就是本仓库 | 快 | `scripts/scopes/git.py` |
| `state` | 状态层是真的：看板形状与闭集、完成态可核验证据、INDEX 与现算一致 | 快 | `scripts/scopes/state.py` |
| `worktree` | 一个任务一棵树是真的：树—分支—看板三边对得上，收尾不半途 | 快 | `scripts/scopes/worktree.py` |
| `build` | go build / vet / gofmt / go 指令 / 证据时效 | 慢 | `scripts/scopes/build.py` |
| `baseline` | 账本格式、豁免保质期、总数只减不增 | 快 | `scripts/scopes/baseline.py` |

每个域一份反向语料：`scripts/tests/cases/<域>.py`。`reverse.py` 的 `coverage()` 机器判两件事——
注册域没有语料文件是失败，`REFLECT` 里的 code 既没样本又没进该域的 `UNCOVERED` 也是失败。

## 规则 ↔ 断言

| # | 规则 | 断言 | 严重度 | 反向样本 |
| --- | --- | --- | --- | --- |
| 1 | 命令只从 `Makefile` 走 | `scope=cmd`：CMD001 表里有 target 里没有、CMD002 target 有表里没登记、CMD003 Makefile 指向不存在的脚本、CMD004 脚本既不当命令也不被引用、CMD005 样本为 0 或缺输入 | ERROR | CMD001–CMD005（各一条独立夹具）+ CMD00n 三方一致正对照 |
| 2 | 模块要在两处登记 | `scope=modules`：MOD001 未注册、MOD002 死引用、MOD003 只 import 不挂、MOD004 形状不完整、MOD005 样本为 0、MOD006 缺 codegen 标记块（`make module-new` 无处写注册）、PAGE001 `modules/` 下的列表 handler 解析了 `pageNum` 却没走 `r.Paginate`（另起一套列表形状） | ERROR | `make selftest`：MOD001–MOD006、PAGE001、MOD003c（注释里的挂载不算）、MOD00n / MOD006n / PAGE001n 正对照 |
| 2a | 全局鉴权门不能被删或挪后 | `scope=modules`：GTE001（`r.Use(jwt.Gate())` 缺失或在 html/admin.Routers 之后）；权限规则在数据侧（T-47）：`sys_api_rule(method, path)` → `sys_api.perm`，`perm_test.go` 的 `TestSeedRulesCoverTheMatrix` 直接读迁移脚本核 17 条关键路径——**规则少一行 = 门少守一条路由**，这是唯一会红的地方 | ERROR | `make selftest`：GTE001（注释掉）、GTE001b（顺序颠倒）、GTE001n 正对照；`go test ./app/core/routers/`：匹配算法 14 条 + 种子覆盖 17 条 |
| 2b | 分层单向：`gin.Context` 只进 api 层，模块之间不引对方本体（D-26） | `scope=platform`：LAY001 持久化层 import gin（**ERROR**，2026-12-04 清到 0 并升档：要用的值摘成参数传进 model——ip / User-Agent / userId / method / path；导出收 `http.ResponseWriter`）、LAY002 模块 import 另一个含 api.go/service.go 的模块包（ERROR；存量 **8 条**已逐条盖章进 `accepted.json`，复查 2026-12-31，门禁显示为 `WARN 基线内`；新欠当场拦） | ERROR | `make selftest`：LAY001 / LAY001e（档位）、LAY001m（`*/model/*.go` 形状）、LAY002 造跨模块 import、LAY001n/LAY002n 正对照（引共享模型包不报） |
| 2f | 矩阵明写的严重度必须与断言实现一致 | `scope=hooks`：HOOK008（矩阵里 `` `CODE`（WARN） `` 紧贴写法声明严重度、与源码实际报的不符 = ERROR） | ERROR | HOOK008（矩阵写 GOOD001 是 ERROR，源码只报 WARN）+ HOOK008n 正对照 |
| 2e | 能力矩阵引用的断言必须真实存在 | `scope=hooks`：HOOK007 两支——矩阵「判定」列引用的 code 没有任何 `REFLECT` 登记（ERROR）、用 `CMD00x` 这类字母后缀占位符当编号（ERROR，机器永远核验不到它） | ERROR | HOOK007（矩阵写 GHOST999）、HOOK007b（矩阵写 CMD00x 占位符）+ HOOK007n 正对照 |
| 2d | 仓库内不许出现 GOPATH 泄漏（`.go/`） | `scope=platform`：PLT001（事后发现：`.go/` 已在磁盘上，判 WARN）；`scope=build`：BLD007（**事前判**——`mise.toml` 的 `GOPATH`/`GOBIN` 落在仓库内就报 ERROR。两条一起才闭环：只做事后发现等于每次都晚一步，只做事前判则防不住手工 `export GOPATH=$PWD/.go`） | WARN / ERROR | PLT001 + PLT001n 正对照；BLD007（`{{config_root}}/.go`）、BLD007b（相对路径 `.go`）+ BLD007n 正对照（`{{env.HOME}}/.go`） |
| 2c | 错误不裸透传；原子性靠事务而不是回删补偿（D-26） | `scope=platform`：ERR001 api 层把 `err.Error()` 直接塞进返回（**ERROR**，2026-12-04 清到 0 并升档：128 处收口成 `R.FailErr`/`R.FailParam`/`R.FailResult`；日志里的 `err.Error()` 不报）、TXN001 `model.go`/`service.go` 用 `defer`+`recover()` 兜底补偿（**ERROR**，2026-12-04 清到 0 并升档：`SaveUser` 改成 gorm 事务，用户行 + `sys_actor` + 角色关联 + 岗位关联要么全成要么全不成）。**判不了**：「这一次写了几张表、该不该开事务」静态分析判不了，留待 application 层落地后加断言 | ERROR / WARN | ERR001、ERR001b（api 层写日志的 `err.Error()` 不报）、ERR001c（同行既有日志又有裸返回：ERROR 且只算一处）、ERR001n、TXN001、TXN001n |
| 3 | 提交前 `make check` 退出码 0；合并前 `make check-all` | `scope=build`：BLD003 编译/vet 失败、BLD005 未 gofmt；BLD001/BLD002 证据缺失与过期为 WARN（留痕是流程账，不当提交门）。`.harness/git-hooks/pre-commit` 由 `make init` 通过 `core.hooksPath` 装上，跑快域 `scope=hooks`：HOOK006 `core.hooksPath` 没指向 `.harness/git-hooks`（判 WARN：钩子装机是每台机器的状态，新克隆天生没装，判 ERROR 会让干净检出永远是红的） | ERROR / WARN | BLD003、BLD005、BLD001、BLD002、HOOK006 + 正对照 |
| 4 | go 指令不低于 `go_version_min` | `scope=build`：BLD006 | ERROR | BLD006 + BLD006n |
| 5 | 密钥与本地覆盖配置不入库 | `scope=secret`：SEC001 高熵、SEC002 弱默认（WARN）、SEC003 覆盖文件被跟踪、SEC004 样本为 0、SEC005 高熵键只在 gitignore 排除的本地文件里（WARN，点名不判入库） | ERROR / WARN | SEC001、SEC001b（未跟踪且没被排除→仍算入库）、SEC002、SEC003、SEC004、SEC005 + SEC00n（`${...}` 占位符不报） |
| 6 | 生成物跟着源码走 | `scope=stale`：STL001 三方元数据一致、STL002 产物引用齐全、STL003 时效（限时；比的是**改过 `@Router` 行的提交**而不是「碰过文件的提交」——只改 handler 正文不该判过期，2026-12-04 现场）、STL004 paths 空（WARN）、STL005 样本为 0；`scope=platform`：STL006 挂载目标：构建产物缺失判 **ERROR**（真死路由）；运行时上传目录（`static/images`，gin 的 SaveUploadedFile 会 MkdirAll）缺失是正确状态不报，被 git 跟踪才报 ERROR、STL007 `web/` 下有目录没被任何 `r.Static()` 覆盖且没在 `.harness/specs/web-artifacts.json` 里逐条写理由保留（WARN）、MENU001 `sys_menu.component` 的键在 `web/admin` 产物里不存在、MIG001 model 的 `TableName()` 在 dump 里没有 `CREATE TABLE`、MIG002 有 model 的表没进 `cmd/migrate` 的清单（漏一张 = 那张表永远迁移不到） | ERROR / WARN | STL001、STL002、STL004、STL005、STL00n、STL006、STL006n、STL006r（运行时目录缺失不报）、STL006t（运行时目录被 git 跟踪）、STL007、STL007n（保留清单里的目录不报）、MENU001、MENU001n、MIG001、MIG001n、MIG002、MIG002b（清单解析到 0 项）、MIG002n。STL003 用真实 git 提交 + 回填日期造（STL003/STL003n） |
| 7 | 账本只减不增、豁免要盖章 | `scope=baseline`：BASE011 格式/必填、BASE012 过期、BASE013 上升、BASE014 可刷新（WARN） | ERROR / WARN | BASE011、BASE011b、BASE012、BASE013 + BASE00n 零基线正对照 |
| 8 | 入口与磁盘对齐 | `scope=entry`：ENT001/002 header、ENT003 行数、ENT004 地图双向、ENT005 规则无载体、ENT006 未注册 scope、ENT007 派生索引、ENT008 样本为 0、ENT009 入口里点名的 `.sql`/`.sh` 必须真存在（判据只认这两类：照着做会先撞墙的那一类） | ERROR | ENT001–ENT009 + ENT00n / ENT009n 正对照 |
| 9 | 结论 = 命令 + 退出码 + 完整输出 | `scope=build`：BLD001/BLD002 管证据在不在、新不新；证据内容本身是不是真的判不了（脚本不能替人相信一句话） | WARN | BLD001、BLD002 |
| 10 | 一次一类修改；一个任务一棵树，看板先登记再开树 | `scope=worktree`：WKT001 任务已 done 而树还在（收尾做了一半；**按「这份工作合进主树没有」分两档**——还没合进去是 ERROR，done 与未落地互相矛盾、撤它就是删掉没做的事；已合进去只 WARN，因为提交途中的树本来就是 dirty，把「脏」也当 ERROR 会把「标记 done 再提交」这一步自己挡在门外）、WKT002 树在看板里没人登记或任务还挂 open/blocked（顺序反了）、WKT004 树的分支既不是 `task/<id>` 也不是目录名。树的事实源是 `git worktree list`（布局之外的树照样判），WKT003 另管 `<主树>-wt/` 下不是工作树的残骸。WKT005 管**会话沙箱树**（分支 `pi/*`，agent 自己建的、不归看板管）：`worktree_sandbox_days`（N=7）限时，树龄取 min(HEAD 提交距今, 树目录 mtime 距今)——只取 HEAD 会让今天刚建的会话树因为从旧提交分支而当场 ERROR。**判不了**：「忘了开树」（任务可能在别人机器上做）、「改前 `git status` 干净」 | ERROR / WARN | WKT001（已合并 → WARN 且消息点名 `make task-done`）、WKT001b（已合并但还有没提交的东西 → 仍 WARN，消息要点名那笔改动）、WKT001c（未合并 → ERROR）、WKT002（无对应任务 + status=open 两式）、WKT003、WKT004、WKT002x/WKT004x（树建在布局之外）+ WKT005/WKT005w（会话沙箱陈旧：ERROR/WARN 两档）+ WKT00n5/WKT00n6（布局之外三边对齐、今天刚建的会话树） 树—分支—看板对齐正对照 |
| 11 | 判不了就说判不了 | 各域的样本守卫（MOD005 / SEC004 / STL005 / ENT008 / CMD005 / MSG005）+ `not_applicable` 清单；BLD004 两条分支——Go 工具链缺失、排除本地产物后没有 .go 可判——都走 WARN 并登记 | ERROR / WARN | 每条样本守卫都在 selftest 里单独造一例「目录为空」；BLD004 造得出「没有 .go」这一支，「工具链缺失」那一支故意不造（等于依赖坏环境） |
| 12 | 一次提交说一件事 | `scope=commit`：MSG001 空标题或裸动词、MSG002 超 `subject_max_chars`、MSG003 标题并列（两个及以上「，」子句）、MSG004 正文出现顺带/另外/同时/此外、MSG005 拿不到消息。同一份 `check_message` 由 `commit-msg` 钩子在落笔时判 ERROR | WARN（钩子侧 ERROR） | MSG001–MSG005 + MSG00n 合规消息正对照 |
| 13 | 一次修改走五段，每段有过法 | `scope=workflow`：FLOW001 flow.json 缺/坏/stages 空、FLOW002 阶段与 REQUIRED_STAGES 不齐、FLOW003 阶段既无 gate 又无 manual、FLOW004 门径不是 Makefile 的 target（含 Makefile 读不到）、FLOW005 转移表空/指向不存在的阶段/没写条件/非末阶段无出口、FLOW006 声明账本缺或一条没声明、FLOW007 声明未装机、FLOW008 装机未声明、FLOW009 SKILL.md 三条验收缺一、FLOW010 契约六问缺一 | ERROR | FLOW001–FLOW010（各一条独立夹具，含三条 FLOW005 变体与两条 FLOW006 变体）+ FLOW00n 最小仓库正对照 |
| 14 | 状态层是事实：闭集取值、完成态带证据、INDEX 只派生 | `scope=state`：STATE001 看板缺/坏/tasks 空、STATE002 条目缺必填或 `updated` 坏/在未来、STATE003 status/priority 越出闭集或 blocked 没写等什么、STATE004 id 重复、STATE005 done 无证据或证据格式不认识、STATE006 证据核验失败（无 git 时 WARN + 判不了）、STATE007 INDEX 与现算不一致（`--fix` 可重建）、STATE008 看板过期（30 天 WARN、两倍 ERROR）、STATE009 文档点名的证据文件必须还在（看板 / 门记录 / memory / specs 里写了 `verify-<UTC>.txt` 就得有那个文件；一条点名都没有也报 WARN） | ERROR / WARN | STATE001–STATE009（含两条 STATE002 变体、三条 STATE003 变体、STATE006 的 path/commit 两式、STATE009 的两式：文件被删 / 一条没点名）+ STATE00n 现算 INDEX 正对照 |
| 15 | 至少一个不依赖本机的执行点 | `scope=cicd`：CICD001 `.github/workflows/` 下没有任何工作流、CICD002 工作流没有一步跑 `make check`（或其超集 `make check-all`）、CICD003 跑门禁的那一步带 `continue-on-error: true` 或 `if: false`。远端是否启用 Actions、是否设成合并必需判不了，登记 `not_applicable` | ERROR | CICD001–CICD003 + CICD00n（跑 `make check`）/ CICD00m（跑超集）两条正对照 |
## 工具层自家规矩 ↔ 断言

这几条管的是 harness 自己，不面向业务代码，所以不占上面「硬规则」的编号——但一样要有断言。

| 规矩 | 断言 | 严重度 | 反向样本 |
| --- | --- | --- | --- |
| 每个域必须说清自己管什么（`PLAN`）与能报哪些 code（`REFLECT`），且与源码逐条一致 | `scope=hooks`：HOOK001 registry ↔ scopes/ 双向、HOOK002 空登记、HOOK003 登记了源码里没有的、HOOK004 源码会报但没登记、HOOK005 共享 helper 提到没人认领的 code | ERROR | HOOK001/001b/001c、HOOK002、HOOK003、HOOK004、HOOK005 + HOOK00n 干净树正对照 |
| 加断言的同时加语料；注册域不许没有 `cases/<域>.py` | `make selftest` 的 `coverage()`（不是 scope：它判的是语料库自己，找不到「违规仓库」去扫） | selftest 退出码 1 | 由 reverse.py 自检：删一个 `cases/<域>.py` 立刻红 |
| 工具层文件按角色有行数额度，超限即该拆 | `scope=budget`：BUDGET001 超额度、BUDGET002 额度表坏或样本为 0 | ERROR | BUDGET001、BUDGET002、BUDGET002b（0 样本）+ BUDGET00n 正对照 |
| 直接 `git -C` 的调用要么带 `env=gitenv.clean()`，要么紧邻注明「目标就是本仓库」；否则以后拿它读别的树时钩子环境会串台（T-26 只钉住 wt.git() 一个入口，来源：lessons L-15） | `scope=git`：GTE001 AST 扫 `.harness/scripts/**/*.py`，调用跨行范围加上一行里找 env 或注释 | ERROR | GTE001（违规）、GTE001b/c/d（env、上一行注释、行尾注释三种正对照） |
| 本地产物目录（`.go/` 缓存、`node_modules/`、`__pycache__/`…）只有一份清单：`scopes/common.py` 的 `LOCAL_ARTIFACTS`，`build_guide` / `entry` / `secret` / `git_clean` / `go_files` 都走它。shell 里的 `find … -not -path` 也算一份抄本——收了五处、漏了第六处，现场见 lessons L-8 | 间接由 ENT007 判（派生索引在「有缓存的树」与「干净检出」上必须一致）与 BLD004/BLD005 判（gofmt 不许扫进依赖源码，也不许在没得扫时沉默） | ERROR / WARN | ENT007b（跨树复现正对照）、BLD005b（缓存里的依赖不算欠账）、BLD004（排除后无 .go 可判） |
| 「哪些 `.go` 算本仓库的源码」只有一份实现：`scripts/go_files.py`（先 `is_file()` 再按整条路径段排除）。Makefile 的 `fmt` 与 `build` scope 都调它——一条命令和一个门禁各算一遍，漂移的形态就是「`make fmt` 红了但 `make check` 绿」 | `scope=build`：BLD004（清单为空 = 判不了，不沉默）、BLD005（未格式化） | ERROR / WARN | BLD005c（`nested.go/` 目录里那个文件只报一次：目录本身没混进清单）、BLD004 + BLD005n/BLD005b 正对照 |
| 「这条路径 git 会不会带走」只有一份答案：`scripts/tracked.py`（问 `git ls-files --others --ignored --exclude-standard --directory`）。派生索引与被排除文件的密钥判定都问它；读不到 ignore 规则（没有 git）时一律当会入库，并登记 `secret:gitignore 判定` 为判不了 | `scope=entry`：ENT007 判两台机器看到的磁盘是否同一张；`scope=secret`：SEC005 把「不入库但本地是真凭据」点名而不是沉默 | ERROR / WARN | ENT007c（带 gitignore 本地目录的树上生成索引，没有它的检出也认它新鲜）、SEC005 + SEC001b（未跟踪但没被排除的仍算入库） |
| 「这份工作落地了没有」只有一处判定：`wt.py` 的 `tree_state()`（工作区干净吗、HEAD 已合进主树吗）。`make task-done` 两条都要（脏就不许撤），WKT001 只按第二条分档——CLI 与门禁各算一遍的漂移形态就是「脚本说可以撤、门禁说这是欠账」，本批现场是撤树这一步在门禁里根本走不通（lessons L-10）。读不出来时两个布尔给 `None`，门禁按 ERROR 走，不许冒充已落地那一档 | `scope=worktree`：WKT001 按「已合并」分档，「还有没提交的」只写进消息 | ERROR / WARN | WKT001（已合并 → WARN）、WKT001b（已合并但没提交 → 仍 WARN 且消息点名那笔改动）、WKT001c（未合并 → ERROR）；把档位钉死成单一档、或假装 `tree_state` 永远返回「干净 + 已合并」，对应样本立刻变红 |
| 「跨树读 git」只有一份环境：`scripts/gitenv.py` 的 `clean()` 剥掉 `GIT_DIR`/`GIT_INDEX_FILE`/`GIT_WORK_TREE`/`GIT_COMMON_DIR`/`GIT_OBJECT_DIRECTORY`/`GIT_ALTERNATE_OBJECT_DIRECTORIES`/`GIT_NAMESPACE`。`wt.git()`（worktree 域与 `make task-new`/`task-done` 唯一的 git 入口）带上它；`wt.git_raw()` 保留不 scrub 的原样，只给反向样本用（T-26、lessons L-15 的两次命中分别是「判不了」与「假阳性 WKT004」） | selftest 语料钉住：`WKT004e` 证明不 scrub 时读到的是主树的分支，`WKT00n4` 证明钩子环境下读兄弟树一条不报；把 `wt.git()` 的 `env=` 摘掉，`WKT00n4` 当场变红（2026-10-30 实测） | ERROR（拦提交） | WKT004e（泄漏是真的）、WKT00n4（正对照：scrub 在位时一条不报） |

code 的命名本身也是一条规矩：**3–6 个大写字母 + 三位数字**（`hooks` 的 `CODE_RE` 就按这个匹配）。
两字母前缀（试过 `WF001`）不会被源码扫描看见——登记了、源码里也有，但对账那头是瞎的，
于是 `FLOWxxx` 这种改名比放宽正则更省事：正则一放宽，`GB001`、`ID001` 之类也会被抓进来。

## 判不了（不是通过）

| 情形 | 现在怎么处理 |
| --- | --- |
| `@Router` 注解只有 10 条、集中在 2 个文件（`modules/auth/api.go`、`modules/sys/user/api.go`），而模块有 20 个 `router.go` | 注解集非空，STL003 走正常分支（时效该判就判）；**覆盖率不足**与「注解↔真实路由一致」没有判据，登记在能力矩阵 A10 |
| `--scope baseline` 单查 | 上游没跑，降级与新欠判不了；调度器输出里明说 |
| 没有 git（导出、裸文件目录） | BASE013、BLD002、STL003 全报 WARN + 判不了；STATE006 的 `commit:` 证据同此处理 |
| 拿不到 worktree 清单，或某棵树读不出分支 | WKT003 报 WARN 并登记 `worktree:…` 为判不了——有树却对不上账时不许沉默 |
| 树 done 而这份工作有没有落地读不出来（树的 HEAD 读不出、`merge-base` 失败） | 登记 `worktree:…` 为判不了，同时**按 ERROR** 报 WKT001：判不了不许冒充「已落地」那一档。这一支没在语料里造假夹具（要故意把 git 弄坏），靠当场替换 `tree_state` 复现，数字记在本批门记录 |
| WKT001 的 WARN 档（这份工作已落地，只差撤树）要不要限时 | 限时：`config.json` 的 `worktree_done_days`（N=7）——树的 HEAD 距今 ≥N 天 WARN、≥2N 天 ERROR，与 STATE008 同一「限时而非禁止」形态。年龄事实源取树 HEAD 的提交时间（看板条目没有 done_at）；天数只在 `scripts/ageing.py` 的 `age_days()` 算一处，`stale`、`state`、`wt.py` 都调它，没有第三份抄本 |
| 一条门禁给出的出路到底走不走得通 | 判不了：机器能判「消息里有没有 code」，判不了「照着消息做能不能做完」。本批就是靠这条人判抓出来的——WKT001 让人「撤树或改回 doing」，而那两步各自被别的门禁挡住。做法写进 lessons L-10：新加或收紧断言时，把它给的两条出路真走一遍 |
| 已经提交进历史里的凭据 | 判不了：`secret` 扫的是工作树里的文件，看不到 `git log` 里被删掉的旧版本。`config.yaml` 的 `jwt.secret` 在 T-19a 换成 `${THOOH_JWT_SECRET}` 之后，SEC001 那条发现就消失了——**发现消失不等于风险消失**，那个值仍在历史与客户现网里。做法是轮换 + 让现存 token 失效，账挂看板 T-6；不拿「文件干净了」当「密钥安全了」 |
| `wt.py` 的写路径（`task_new` 有没有把状态写到被读取的那一份） | 判不了：`tests/cases/` 喂的是 scope 的 `run(ctx, findings)`，不是命令级夹具；给 `wt.py` 建一套端到端夹具的成本不抵收益。落法是当场用真 git 仓库跑一遍并把输出写进门记录（现场：T-21），靠 lessons L-12 那条人判规矩 |
| 新写一处 `subprocess` 直接调 `git -C` 而没走 `gitenv.clean()` | 判不了：现在的语料钉的是 `wt.git()` 这一个入口，钉不住「别人另写一个」。做法登记成 T-35（拟一条静态断言扫 `.harness/scripts/**/*.py` 里带 `"git", "-C"` 的调用，要求同一语句里有 `env=gitenv.clean()`，或在紧邻注释里写明这是单仓库内的调用） |
| 排除本地产物目录后没有 .go 可判 | BLD004 报 WARN 并登记 `build:gofmt`；「扫到 0 个文件」与「格式全对」长得一模一样 |
| 慢域被跳过 | 打印「已跳过慢域（N）：build——不是通过」，退出码不受影响 |
| `make help` 里每条命令是否真的跑得通 | `cmd` 域只判 target 与命令表一一对应，不执行命令——判不了。做法是人逐条跑（改清单或改工具层之后必跑，lessons L-8 的现场就是 `make fmt` 炸而门禁全绿）；不拿「有 target」当「能跑」 |

## 账本

- `.harness/baseline.txt`：首版为空（零基线）。bootstrap 当天的 ERROR 要么修掉，要么逐条进 `accepted.json`。
- `.harness/accepted.json`：`scope`/`path`/`fingerprint`/`count`/`reason`/`owner`/`review_by` 全必填。
  指纹 = `code:` + 消息里数字抹成 `#`；改消息措辞等于作废一条已盖章的豁免（BASE012/BASE011 会追）。
- 账本 `.harness/baseline.txt` 现存 **0 条**；豁免 `.harness/accepted.json` 现存 **8 条**（全部是 `platform`/LAY002 的跨模块耦合，见能力矩阵 A2）。两本账分开读，别把 0 与 8 当成矛盾。
- baseline 的历史：原有的一条（`config.yaml` 的 `jwt.secret`，SEC001 高熵入库）在 T-19a 之后**没有对应的
  发现了**，于是刷掉（前后条数 1 → 0，写在门记录 20261029T012600Z）。刷它是因为豁免的前提没了，
  不是因为密钥问题解决了——轮换与历史值仍挂看板 T-6，见上「判不了」表。

## 第二期不做的事（写明，避免当成已完成）

- `retro`/`round` 复盘脚本（事实底板：数字先算，AI 只在数字上写；环比 ERROR 与手册行数）：
  第三期，已作为 `T-7` 进看板。
- 流程层与状态层已上线：`workflow/flow.json` + `skills` 双向对账（`scope=workflow`）、
  看板 + 派生 INDEX（`scope=state`）、门记录与笔记模板（`stack-templates/`）、
  决策三态目录（`specs/notes/{proposed,implemented,rejected}/`）、
  任务级隔离 `make task-new`/`task-done`/`task-list`（`scope=worktree`）。
- 提交信息钩子已上线（`git-hooks/commit-msg` + `scope=commit`）；没上线的是**历史扫描**：
  本域只判 HEAD，不回头改旧提交——重写历史的代价高于一条措辞欠账。
- 「文档点名的路径必须存在」这类断言：本仓库大量反引号写的是**目标代码**路径，
  按仓库根判会产出一批语义正确的误报，只保留链接与 code/scope 名的检查。
