# 决策记录（全仓级）

只放 `scope: *` 的决策。模块级决策进 `.harness/specs/notes/` 用 `scope` 字段标归属——
不另建第二套目录树。每条带 `written_by` / `version` / `supersedes` / `status`。
作废不删：`status: superseded` 保留痕迹，因为「当初为什么这么定」是这层唯一的存在理由。

## D-1 记忆只放 `.harness/` 内

- 决策：全仓决策进 `.harness/memory/decisions.md`，模块级进 `.harness/specs/notes/{proposed,implemented,rejected}/`。
- 为什么：两处都写 = 两处都不维护；跨会话召回需要一个能被断言检查的位置。
- 被否：独立 `docs/decisions/`（要额外记路径映射，且不在 verify 的检查面上）。
- written_by: session 2026-10-28 / version: 1 / supersedes: — / status: active

## D-2 入口 = 根 + 每个一级目录各一份

- 决策：根 `AGENTS.md` 管全仓与任务路由；`admin/ app/ common/ modules/ pkg/ web/` 各一份，
  header 为 `<!-- agents: scope=<目录> parent=. -->`，`parent` 必须指向存在的入口。
- 为什么：覆盖默认是「少而广」，但这六个目录的硬规则确实不同（`modules/` 管注册协议、
  `web/` 管「产物禁止手改」、`pkg/` 与 `common/` 管基础设施边界），差异写进根文件会撑破行数上限。
- 依据：宿主实测（D-3）证明子目录入口真的会进上下文；没实测前不许写第二份。
- 被否：只写根文件（`web/` 与 `modules/` 的规则会被埋在 150 行里）；每个二级目录一份（副本同步成本）。
- written_by: session 2026-10-28 / version: 1 / supersedes: — / status: active

## D-3 实证宿主会按目录注入子目录 AGENTS.md

- 做法：`probe/AGENTS.md` 写一行唯一标记，同目录 `notes.txt` 写「本文件没有标记」；让子代理只读
  `notes.txt`，再从上下文回答是否出现该标记。
- 结果：标记出现在子代理上下文（来源指向 `probe/AGENTS.md`），同一标记也出现在主会话上下文——
  按目录解析成立，不是只读 cwd 及其祖先。
- 留痕：宿主 Qoder Desktop（会话 39df461d），日期 2026-10-28，结论「分层入口可用」；探针测完即删。
- written_by: session 2026-10-28 / version: 1 / supersedes: — / status: active

## D-4 memory / specs / tasks / deliverables 全部入库

- 决策：上述四类进 git；`.go/`（mise 把 GOPATH 指向仓库内缓存）与 `.idea/` 不入库。
- 为什么：换机器或换 agent 后「为什么这么定」「下一步做什么」必须还在；`.go/` 是 274 MB 依赖缓存。
- 代价：`.gitignore` 若有 `.*` 这类整类忽略规则，必须显式放回 `.harness`，否则整层被静默忽略
  （本仓库上游的 `.*` 正是这种情况，已实测）。
- written_by: session 2026-10-28 / version: 1 / supersedes: — / status: active

## D-5 脚本权限：只报告，`--fix` 只重建派生数据

- 决策：`--fix` 白名单只有 `ENT007`（重生成 `codebase-guide/index.json`）；写证据、选版本、补理由一律不自动。
- 前置：`--fix` 要求工作区除目标文件外干净；`.go/`、`.idea/` 等易变路径不参与「干净」判定。
- 为什么：脚本代劳写证据等于伪造；易变路径不排除会让 `--fix` 永远拒绝执行（断言坑 #2）。
- written_by: session 2026-10-28 / version: 1 / supersedes: — / status: active

## D-6 空基线 + 逐条显式豁免

- 决策：`baseline.txt` 首版为空；bootstrap 当天的 ERROR 不整表灌入，只把确实该留到下一轮的一条
  逐条写进 `accepted.json`，带理由、负责人、复查日期 2026-11-28。
- 为什么：零基线要求首版为空；豁免必须有人和日期，否则只是没人负责的注释。
- 账本前后条数：baseline 0 条 + accepted 1 条，只减不增。
- written_by: session 2026-10-28 / version: 1 / supersedes: — / status: active

## D-7 两期交付：一期入口 + 断言，二期流程 + 状态

- 一期：`AGENTS.md` 七份、`verify` 六域（entry / modules / build / stale / secret / baseline）、
  `baseline` 与 `accepted`、git hook、反向测试。
- 二期：`workflow/` 与 `gates` 域、`skills/` 与声明账本双向对账、`INDEX.md`、复盘与环比脚本、
  任务看板断言、`commit-msg` 钩子。
- 为什么：一期只交付「能判分的最小完整状态」；未上线的域不注册，避免「声明即承诺」变成空头支票。
- written_by: session 2026-10-28 / version: 1 / supersedes: — / status: active

## D-8 首批 scope 的取舍与被否项

- 上线：`entry`、`modules`、`build`（慢域，读证据）、`stale`、`secret`、`baseline`（最后跑）。
- 因无样本被否：接口注解与 `swagger.json.paths` 对账。全仓注解 0 处、`paths` 为空，样本数为 0 的
  断言和全绿长得一样（断言坑 #11），改由 `STL004` 报「空壳」WARN。
- 人判：web 构建产物是否与后端同步（前端源码不在本仓库，没有可判死的输入）。
- 未上线的 `gates` / `notes` / `worktree` / `conf` 域不注册：没实现的不许广播。
- written_by: session 2026-10-28 / version: 1 / supersedes: — / status: active

## D-9 Go 1.25 升级与 6 条 vet 的处置

- 决策：`go.mod` 的 `go` 指令升到 1.25（toolchain 由 mise 提供 go1.25.4），并真修 6 条 vet：
  信号通道加缓冲、两处日志格式串、三处 `string(int64)` 改 `strconv.FormatInt`。
- 为什么：仓库 0 个 `_test.go`、无 CI、无 lint，`go vet` 从未在本仓跑过；升级后「非常量格式串」
  检查（Go 1.24 起）开始报，属升级暴露的存量，不是 1.25 的兼容性破坏。
- 影响：`getRouters` 返回的路由名从乱码 rune 变成数字后缀（前端若按名字持久化会受影响），需人判。
- 被否：把 6 条写进 `accepted` 当存量豁免——否，因为都在 `go vet` 默认集内且修复是局部改写。
- written_by: session 2026-10-28 / version: 1 / supersedes: — / status: active

## D-10 命令集中到根 `Makefile`（唯一入口）

- 决策：仓库根 `Makefile` 是所有命令的唯一入口：`init` / `check` / `check-all` / `check-json` /
  `check-strict` / `fix` / `guide` / `evidence` / `selftest` / `build` / `vet` / `fmt` / `test` /
  `go-all` / `up` / `down` / `clean`。`.harness/scripts/` 里的脚本不再是命令，只被 make 调用。
- 为什么：门禁的价值取决于「顺手能跑」。人记不住 `python3 .harness/scripts/verify.py --root … --all`
  这种串，记不住就跳过，跳过了门禁等于不存在。
- 附带钉死：`GOPATH=$(HOME)/.go`、`GOPROXY=https://goproxy.cn,direct`、`GOFLAGS=-buildvcs=false`
  写在 Makefile 里而不是靠各人 shell。仓库内出现 `.go/` 缓存目录时，一次 `git add -A` 会把上万个
  模块对象写进 `.git`（今天在主树实际遇到，见 lessons L-1）。
- 断言载体：无（对照表第 1 行标「无断言（人判）」）。第二期把「未注册脚本报错」做成 `scripts` 域。
- written_by: session 2026-10-28 / version: 1 / supersedes: — / status: active

## D-11 一期（入口 + 断言）收口

- 事实：`make check-all` 报 **0 ERROR / 6 WARN**，其中 1 条 WARN 是 `accepted.json` 里已盖章的
  `jwt.secret`；`make selftest` 39 条样本全部符合预期（32 违规 + 7 正对照），
  未造样本 2 条（`STL003` 需跨天提交、`BLD004` 需坏环境）——都写进对照表，不当通过。
- 一期实际改动：入口 9 份（根 + 8 个一级目录/`.harness`）、断言 6 个域共 28 个 code、
  状态 3 件（`baseline.txt` 空、`accepted.json` 1 条、`deliverables/evidence/` 1 份）。
- 真修而非记账：`docs/swagger.json` 的 `info.title` 从 `vben-g 接口文档` 改回 `vben-go 接口文档`
  （STL001 报出来的三方不一致，`main.go` 注解与 `swagger.yaml` 都是 `vben-go`）。这是生成物里
  的一次手工纠正，下次跑 `swag init` 会被覆盖成注解的值——方向一致，不必豁免。
- 判不了而不报的东西：`r.Static()` 挂载的目录存在性（`./static/images` 实际不存在）。
  它不在首批商定的四个域里，加进来会把一期范围撑开；记在这里，二期或单独一轮再判。
- written_by: session 2026-10-28 / version: 1 / supersedes: — / status: active

## D-12 阶段清单放 `flow.json`，入口只留指针

- 决策：五段循环（盘点→规划→行动→反思→交付）的阶段、门径、转移只写在
  `.harness/workflow/flow.json`；根 `AGENTS.md` 的「开工四步」保留为压缩版并加一句指针，
  `README.md` 只讲为什么这么排，不复制阶段清单。
- 为什么：两处列同一件事就是两个事实源。阶段进 JSON 才能被断言检查（FLOW002/FLOW005），
  进散文就只能靠人肉对齐。
- 门径的表达：每个阶段要么有 `gate`（必须是 Makefile 里带 `##` 的真 target，FLOW004），
  要么有 `manual`（明写人判与理由，FLOW003）。`plan` 段选后者——意图判不了，不拿弱断言假装守住。
- 复用而非重写：gate 的对账调 `scopes/cmd.py` 的 `make_targets`。「这条命令存不存在」让两个域
  各判一遍，两边会各自漂移，报错的人看不出该信谁。
- written_by: session 2026-10-28 / version: 1 / supersedes: — / status: active

## D-13 阶段 4 只装一条流程：`skills/add-module`

- 决策：交付一条可安装流程 `skills/add-module/SKILL.md`，由 `skills.declared.yaml` 声明；
  其余任务（改 SQL、改前端产物）暂不做成流程，留在任务路由表里。
- 为什么：这条流程的失败模式最贵也最静默——漏登记路由编译照过；它有固定的两段修改点，
  值得写成流程。别的任务还没有「每次都漏同一步」的证据。
- 被否：一上来铺 5–6 条流程——没有装机证据的流程是文档不是流程，且每条都要过 FLOW009 三条验收。
- `skills/` 放仓库根（与 `.harness/` 同级）。它同时是 `entry` 的目录地图项：新增一级目录不进地图
  就报 ENT004，地图与磁盘的一致性是机器判的，不靠自觉。
- written_by: session 2026-10-28 / version: 1 / supersedes: — / status: active

## D-14 看板是唯一「还没做」的事实源，INDEX 只由现算得到

- 决策：`.harness/tasks/board.json` 登记未完成的债（含今天的真实 11 条），`.harness/INDEX.md`
  由 `scripts/discovery.py` 的 `render(root)` 现算；`scope=state` 的 STATE007 用**同一个函数**
  比对内容，`--fix` 走同一条路径重建。
- 为什么：派生数据一旦允许人手改，它就变成第二个事实源。生成与校验共用一份实现，
  「文档说的 / 脚本做的 / 文件实际状态」三边才只剩一个口径。
- 闭集：`status ∈ open|doing|blocked|done`、`priority ∈ high|medium|low`（常量表在 `state.py`），
  同义词一律 STATE003——聚合口径靠闭集成立。
- 完成态必须可核验：`evidence: commit:<sha>`（`git cat-file -e` 查得到对象）或
  `path:<文件>`（磁盘上存在）。没有 git 可问时报 WARN 并登记判不了，不冒充通过。
- 看板时效用限时不用禁止：`board_stale_days`（config，30 天）为限报 WARN，两倍报 ERROR。
- 被否：把「下一步做什么」写进 `deliverables/` 的散文报告——报告是过去时，看板是现在时；
  两者混在一处，过期的那半会把人带偏。
- written_by: session 2026-10-28 / version: 1 / supersedes: — / status: active

## D-15 一个任务一棵树：布局只写在 `wt.py`，门禁 import 它

- 触发事实：2026-10-28 主树工作目录被会话外进程整体重写、337 个未提交文件清零。一次提交是一
  「轮」、一个任务是一条分支，两者挤在同一个工作目录里就要 `stash`——那是让脚本替人保管
  未提交的工作，保管丢了没人发现。
- 决策：树放在仓库**外面**，同级 `<主树目录名>-wt/<看板 id>`，分支 `task/<看板 id>`；
  入口是 `make task-new / task-done / task-list`（`scripts/wt.py`），对账是 `scope=worktree`
  （WKT001–WKT004）。
- 一份布局实现，两处使用：`scopes/worktree.py` `import wt`，不再自己拼 `-wt/` 路径。
  前一版在 scope 里写 `git(root.parent / name, ...)`——那读的是「当前这棵树」的分支，
  每棵树都把自己扫一遍，别人的树一条没看着还全绿。布局漂移的代价就是这种静默通过。
- 脚本改看板是有边界的：`task-new` 成功后把该条写成 `doing` + `worktree=<id>`。这两格是脚本
  刚造出来的**事实**，留给人补一次文件，等于门禁惩罚守流程的人（open + 有树正好是 WKT002）。
  反过来，`task-done` 一个字不写看板：完成与证据是判断，只能人写，脚本只负责在没写时拒绝删树。
- 收尾三条的顺序不许颠倒，且实测过（临时仓库跑通六条路径）：工作区干净 → 看板 done →
  已合进主树，三条都过才 `git worktree remove`。删树会把未提交的东西一起丢掉，所以「脏」必须先判。
- 前缀用 `WKT` 不用 `WT`：`hooks` 的源码扫描按「3–6 个大写字母 + 三位数字」匹配，
  两字母前缀登记了也看不见（lessons L-5）。
- 判而不报的东西：「忘了开树」——任务可能在别人机器上做，主树看不到就不该编一条断言；
  这条留在根 `AGENTS.md` 硬规则 10 靠人守。
- 被否：① 靠 `git stash` 隔离两个任务（丢失无痕）；② 树放仓库内（进 `git status`，
  一次 `git add -A` 就收进提交）；③ `task-done` 顺手把任务标 done（脚本替人认领工作）。
- written_by: session 2026-10-29 / version: 1 / supersedes: — / status: active

## D-16 本地产物目录是一份常量，不是各域的私有排除表

- 决策：`scopes/common.py` 的 `LOCAL_ARTIFACTS` 是「机器本地产物」的唯一清单
  （`.git`、`.go`、`.idea`、`.ruff_cache`、`.venv`、`node_modules`、`__pycache__`），
  `build_guide`、`entry.SKIP_DIRS`、`secret.SKIP_PARTS`（并上它自己的生成物目录）、
  `git_clean` 的 volatile、`build.go_files` 五处都用它。
- 触发事实：这四份各自漂转过。`GUIDE_IGNORE` 少了 `.go`，`make guide` 就把模块缓存写进派生索引，
  干净检出上 ENT007 判「索引过期」；`gofmt -l .` 一份都没用，退出码 2 被报成「工具链不可用」。
  详见 lessons L-6。
- 「生成」与「校验」必须看到同一张磁盘：派生数据可复现才算派生。所以新增的反向样本是
  `ENT007b`——在带缓存的树上生成索引，拿到不带缓存的树上判新鲜度，必须 0 条。
- 判不了的新分支：排除本地产物后没有 `.go` 可扫时，`check_gofmt` 报 BLD004 WARN 并登记
  `build:gofmt`。「扫到 0 个文件」与「格式全过」在输出里长得一样，这是断言坑 #11 的第三次落地。
- 被否：① 删掉仓库里那个 303M 的 `.go/` 缓存当修法（环境里的东西会再长回来，断言照样瞎）；
  ② 给 `gofmt` 传 `.` 再过滤输出（把「不该扫」的东西先扫一遍，代价留在每次跑的门禁里）；
  ③ 每个域自带一份排除表并在文档里提醒保持一致（这正是本次漂移的成因）。
- written_by: session 2026-10-29 / version: 1 / supersedes: — / status: active
- 2026-10-29 追记：本条写「清单只此一处」时只收了 Python 侧，Makefile 的 `fmt` 里还有一份
  `find` 抄本（lessons L-8）；`build.go_files` 也随之挪进 `scripts/go_files.py`，见 D-17。
  本条其余结论不变。

## D-17 「哪些 .go 算源码」的家在脚本侧，不在 scope 里

- 决策：唯一实现是 `scripts/go_files.py` 的 `go_files(root)`——先 `is_file()`，再按整条路径段
  引 `common.LOCAL_ARTIFACTS`；它同时是个 CLI（打印空格分隔的清单，清单为空 exit 2 并说明
  「判不了，不是通过」）。两个消费者：Makefile 的 `fmt` 与 `build` scope 的 `check_gofmt`。
- 为什么不放进 `scopes/common.py`：`common.py` 的额度是 420 行、当时已 416 行，塞进去就撞
  BUDGET001；而调大额度等于给新欠盖章（硬规则不许）。方向和 `worktree` 域一样——
  **约定住在脚本里，scope import 它**（`scopes/worktree.py` 引 `wt.py` 是同一件事的前例）。
- 触发事实：D-16 收了五处 Python 清单，门记录写下「清单只此一处」；同一轮 `make fmt` 仍炸，
  因为 Makefile 里还有一份 `find` 抄本，而 `find -name '*.go'` 也匹配 `.go` 目录本身，
  gofmt 收到目录会递归进 303M 依赖源码。详见 lessons L-8。
- 反向样本：`BLD005c`（`nested.go/` 目录里的文件只报一次——目录混进清单时 gofmt 会递归、
  同一个文件报两遍）。清单为空那一支复用 `BLD004`。
- 被否：① `find . -name '*.go' -type d -prune -o …` 再抄一份排除清单（第六份抄本换第七份）；
  ② `make fmt` 直接调 `verify --scope build`（把慢域的 go build / go vet 一起叫起来，
  一条「列出未格式化文件」的命令变成一次编译）；③ 给 verify 加 `--list-go-files` 旗标
  （调度器是门禁入口，不该兼职当查询工具）。
- 没断言的那半：`make fmt` 作为命令跑得通与否，`cmd` 域判不了（它只判 target ↔ 命令表）。
  这条写进 standards.md 的「判不了」表，靠人逐条跑 `make help`。
- written_by: session 2026-10-29 / version: 1 / supersedes: D-16（`go_files` 的落点） / status: active

## D-18 仓库内容分两半问：机器产物问常量，被排除的问 git

- 决策：「这条路径算不算仓库内容」有两个问题、两个家。① 机器本地产物（`.go`、`node_modules`、
  `__pycache__`…）名字可预测，留在 `scopes/common.py` 的 `LOCAL_ARTIFACTS`；② 用户用
  `.gitignore` 排除的只有 git 知道答案，新模块 `scripts/tracked.py` 一次问完
  （`ls-files --others --ignored --exclude-standard --directory -z`），按前缀逐段比对。
  消费者：`common.build_guide`（派生索引只写会入库的东西）与 `secret`（SEC001 的主语是「入库」）。
- 现场：快进合回 main 后 `make check-all` 立刻 3 条 SEC001，全在被 ignore 的
  `.deploy/config.yaml` 里；`make init` 在主树又重算出带 `.deploy` 的索引——任务树全绿了
  三批，一到主树就炸，因为两边磁盘本来就不是一张。详见 lessons L-9。
- 降级不沉默：被排除文件里的高熵键改报一条聚合 WARN（SEC005，只写键路径与文件名，永不写值），
  弱默认凭据（SEC002）照报——它判的是「有没有用」，与进不进仓库无关。
- 没有 git 时的取向：**一律当会入库**，并登记 `secret:gitignore 判定` 为判不了。
  宁可多报，不许因为读不到规则就静默少扫（断言坑 #11）。
- 被否：① 把 `.deploy/` 写进 `LOCAL_ARTIFACTS`（把「用户主动排除的部署配置」说成「机器缓存」，
  而且每换一台机器就要改一次代码）；② 只判 `git ls-files` 里已跟踪的文件（未跟踪但会被
  `git add -A` 收走的正好是最常见的泄漏路径，等于关掉门禁）；③ 对被排除文件完全沉默
  （跳过多少不留痕，下一个人以为部署配置是干净的）；④ 在主树手改或提交带 `.deploy` 的派生索引
  （把某台机器的本地状态印进仓库内容）。
- 命令面：`make ignored` 把这张排除表变成可看的东西（CMD004 要求新脚本要么注册成命令、
  要么被引用；它确实是个要给人看的调试视图，就登记成命令）。
- written_by: session 2026-10-29 / version: 1 / supersedes: — / status: active

## D-19 收尾的档位只看「落地了没有」；一处判定、两档严重度

- 现场：看板把 T-2 写成 done 的那一刻，`make check` = 1 ERROR / exit 2——WKT001「任务已 done，
  树还在：要么撤树，要么把任务改回 doing」。两句都对，合起来没有出路：`make task-done` 要求
  「看板已 done + 已合并」，而那两条得**先提交**才算数，提交得过钩子，钩子因为树还挂着报 ERROR。
  照着消息走了一遍：`task-done` 回「看板里还是 doing」，写回 done 又撞这条 ERROR。
- 根因（两层）：① 「收尾做了一半」被当成一种状态，其实 dangerous 的那半是**这份工作还没合进
  主树**（撤树就是删掉没落地的活儿），另一半只是空树没撤；② 第一版按 (干净, 已合并) 两个布尔
  分档，实测当场就被推翻——pre-commit 跑在 staged 状态下，`git status --porcelain` 必然非空，
  把「脏」也算进 ERROR 等于**任何一次提交都别想把任务标成 done**。档位只看 merged。
- 决策：这两个事实由 `wt.py` 的 `tree_state()` 算一次，`make task-done`（两条都要，脏就不许撤）
  与 `WKT001`（只看 merged）都问它；已合并 → WARN 并点名 `make task-done TASK=<id>`，未合并 →
  ERROR；读不出来（HEAD/`merge-base` 失败）→ ERROR + 登记判不了，不许冒充已落地那一档。
  「没提交」不再降档，只写进消息：真会丢活儿由 `task-done` 拒绝撤树来挡，不由断言挡。
- 被否：① `--no-verify` 提交这一步（把工具缺陷记在工作头上）；② 先撤树再补 done（要求没满足，
  顺序反了会把没落地的工作删掉）；③ 在 `scopes/worktree.py` 里再算一遍（两份实现迟早漂移，
  形态就是「脚本说可以撤、门禁说这是欠账」，与 L-6/L-8 同机制）；④ 整条降 WARN（未落地那档没牙）；
  ⑤ 按 (干净, merged) 分档（见根因 ②，是这次现尝现推翻的那版）。
- 限时没做：WARN 要按「N 天升 ERROR」得有天数来源，这一域没有——`stale` 与 `state` 已各算一份，
  再算就是第三处抄本。欠账挂 T-15。
- 邻居缺陷（本批没动，挂 T-16）：`task_done` 撤完树打印「分支 task/<id> 留在仓库里——
  git branch -d task/<id>」，而目录名即分支名的人工树（go125 这种）根本没有那个分支。
- written_by: session 2026-10-29 / version: 1 / supersedes: — / status: active

## D-20 私有化交付以 dump 为准，并先修「起不来时的形状」再改模型

- 现场：目标是「客户在自己内网一台机器上把这套后端跑起来」。盘点（2026-10-29）出三件事，都不是
  业务代码问题：① 能用那份 compose 从来没入库——`.deploy/` 被 `.gitignore` 的 `.*` 整目录排除，
  里面的 `proof.yml` 才有 mysql:8.0 + redis:7-alpine + initdb 挂 dump + 密码走 `THOOH_MYSQL_PW`，
  而仓库里的 `docker-compose.yml` 只有 webapp、`Dockerfile` 不 COPY `config.yaml`（裸跑 panic）；
  ② 配置没有环境变量入口（`common/config/app_config.go:102` 只认 `-f` 那一个 yaml），于是密钥
  只能写进入库文件，与 SEC001/SEC002 的账同源；③ `pkg/mysql/mysql.go:108-115` 连不上库时 log 完
  return，`_connect` 仍是 nil，下一行 panic——客户现场第一条错误信息就没有。
- 决策一（口径）：**dump 为准**。`app/admin/model/` 那批旧 RuoYi 模型的 gorm tag 全部改成
  `thooh-go.sql` 里的实际列名/表名（kenam/keval/crtim、mon_job、sys_org、tool_dict*、mon_oper_log…），
  而不是重做 dump。理由：私有化意味着**客户可能已经有库**（从上一版或从对方系统迁来的数据），
  改 dump 等于要求他们跑迁移；而 `modules/` 那一代模型本来就是按 dump 的短列名写的，改完两代归一。
- 决策二（顺序）：先做 T-19（部署侧），后做 T-20（模型对齐），**即使 T-20 才是 `/login 200` 的真凶**。
  判据是「改模型要有能对账的运行环境」：T-19 完成后容器能起、库能连，届时每个模型的漂移都会以
  `Unknown column` 的形式现形，改一个验一个；反过来先改模型，验证只能靠静态比对 dump 文本，
  而静态比对刚刚证明不可靠（盘点报告里「sys_rece / sys_post_actor 疑似对应」就是这么来的）。
- 被否：① 以模型为准重做 dump（要客户跑迁移，且自带 dump 与文档、stale 断言一起跟改）；
  ② 只做部署不修漂移（交付物是「部上了但调不通」，验收口径不成立）；③ 把 `.deploy/` 整目录
  取消 ignore 直接入库（那里头是高熵真凭据，等于关掉门禁；提级只挑 `proof.yml` 的形状，
  值一律走环境变量）；④ 先写一键脚本再起依赖（脚本没法验证自己， lessons L-3 的同一形状）。
- 边界：`mise.toml` 的 `GOSUMDB = "off"`（T-4）是**安全决策**，不由这一轮代劳；私有化确实需要
  离线模块源，但那是「内网 GOPROXY 地址由客户提供」的口径问题，留给人判。
- written_by: session 2026-10-29 / version: 1 / supersedes: — / status: active

## D-21 配置只写形状；账本刷新的数字与「发现消失不等于风险消失」

- 决策：`config.yaml` 从此**不含任何值**——凭据一律 `${THOOH_*}`（必填）或 `${THOOH_*:-默认}`
  （环境坐标）。理由不是审美：私有化交付里「一份能跑的配置」和「凭据不入库」只能靠这个机制同时成立，
  否则客户配置只能像 `.deploy/` 那样躺在仓库外，干净 clone 就起不来（D-20 盘点的三条之一）。
- 展开语义定在三条上，各钉一条单元测试：`:-` 在不在决定「允许空」还是「缺值」（不是看捕获串空不空）；
  注释里的 `${...}` 是文档不是引用（第一版实测把 `VAR`、`NAME` 报成缺值）；裸 `$` 一律不碰
  （`os.ExpandEnv` 会吞掉密码里的 `$`，且一句报错都没有）。
- 顺带修的一处更基本：`panic(R.ReturnFailMsg(msg))` 里 `R.Result` 是结构体值，Go 1.25 运行时打印
  不可输出的复合值只给 `(R.Result) 0x地址`——实测 stderr 里**消息文本一个字都没有**。四个配置失败点
  改成 `log.Fatalf`，配置错误从此可读；这也是 T-19b「依赖连不上要给原因」能成立的前提。
- 账本刷新（BASE014 要求把前后条数记在这里）：改后 `config.yaml` 不再携带高熵值 → SEC001 那条发现
  不存在 → 它盖的豁免变空账。刷新前：baseline 0 条 + accepted 1 条 = 1；刷新后 = 0；
  同一时刻全库 ERROR 0 条（所以「当前 ERROR 全是同一批老账」这个前置条件空成立）。
  `accepted.json` 现在为空数组。
- **风险没有跟着刷新消失**：那个 jwt.secret 仍在 git 历史（`156f892` 及更早）与客户现网里。断言只看
  工作树文件，看不到历史值，所以这条改成看板 T-6 的账 + standards「判不了」表新增一行。
  形状危险写在这里：**发现消失 ≠ 风险消失**，把前者当后者就是自我消账。
- 被否：① 保留 `${}` 之外的第二套覆盖（`-f` 之外再加 `--db-password` flag）——两个入口就是两份事实源；
  ② 直接把 `.deploy/config.yaml` 取消 ignore 入库（那里头是真凭据，等于关掉门禁，与 D-18 同一条理由）；
  ③ 用 viper 的 `AutomaticEnv`（引入键名映射约定，与现有结构体 tag 两套口径并存）；
  ④ 为了留着豁免而保留文件里的高熵值（那正是这次要拿掉的东西）。
- written_by: session 2026-10-29 / version: 1 / supersedes: — / status: active

## D-22 依赖连不上 = 一次性退出；错误里给地址，不给密码

- 决策：连接层（`connectMysql` / `connectRedis`）**返回 error**，只有取连接的入口
  （`mysql.MysqlDb()` / `redis.Client()`）把 error 变成 `log.Fatalf("启动失败：%v", err)`。
  消息口径固定为「角色 + `user@host:port/dbname` + 底层原因」，密码与完整 DSN 一律不进消息
  （这行会进容器 stdout，可能被采集留档）。
- 理由：`MysqlDb()` 实测有 260 个调用点、`redis.Client()` 5 个，且绝大多数本来就不检查错误。
  逐个改成 `(x, err)` 是一轮独立重构，还会把「起不来的原因」拆成 260 种说法；而这一轮（D-20 的①②③）
  要的是干净 clone 起不来时**一句话能定位**。
- 被否：① 保持返回 nil 让调用点自己检查（现实是不会检查，等于现状）；② 启动时预连接、运行时容忍
  （进程活着但每个请求 500，被 gin 的 Recovery 咽掉——比崩一次难查得多）；③ 消息里带完整 DSN
  「方便排查」（就是把凭据写进日志）；④ 留着 `panic`（panic 在启动路径给的是运行时栈，
  在请求路径被咽掉，两种都不是一条原因）。
- 同一批修掉的相邻 bug：从库关闭时 `currentDB` 是 nil，`MysqlDb(true)` 用到才炸——现在默认「当前库=主库」。
- 边界：连不上就退，`restart: always` 下会崩溃循环，这一层交给 compose 的 healthcheck 与重启策略（T-19c）；
  `config.Database.ConnMaxLifetime` 被代码写死的 `time.Hour` 忽略，本批不动，别当成已修。
- 实测与反向验证写在门记录 20261029T013600Z。
- written_by: session 2026-10-29 / version: 1 / supersedes: — / status: active

## D-23 GOSUMDB 改回 sum.golang.org，GOPROXY 不动

- 决策：`mise.toml` 的 `GOSUMDB = "off"` 改为 `"sum.golang.org"`；Makefile 与 mise 里的 `GOPROXY=https://goproxy.cn,direct` 保持不变。
- 理由：关掉校验和库 = 首次下载的依赖没人背书，供应链完整性只剩 go.sum 的「首次信任」。goproxy.cn 会代理 sum.golang.org 的校验查询，国内网络下保持可用。
- 被否：只在本文件说明「为什么必须关」——没有已知必须关的理由，写理由等于给风险盖章。
- 边界：完全离线/内网环境需另设公司代理或 `GONOSUMDB` 仅限私有模块，不要再整体关闭。
- written_by: agent T-4 / version: 1 / supersedes: — / status: active

## D-24 旧 jwt.secret 已入 git 历史，只能轮换；弱凭据同口径

- 决策：旧 `jwt.secret`（156f892 及更早）永久留在历史里，视为已泄露，**轮换**而不改写历史。三件事：
  ① 新值用 `openssl rand -base64 48` 生成，只写进本地 `.env` 的 `THOOH_JWT_SECRET`，不进任何入库文件；
  ② token 失效：JWT 为无状态签名，换密钥后旧密钥签的 token 验签全部失败，用户需重新登录，无需额外吊销表；
  ③ 部署侧：本地 `.deploy/config.yaml` 的 `jwt.secret` 由明文改为 `${THOOH_JWT_SECRET}`，与 `.env` 同步（两者均 gitignore，不提交）。
- 现网待办（需人工）：客户现网把 `THOOH_JWT_SECRET` 设为新生成的值（不得复用旧值或本地值），重启服务；
  同时轮换曾在历史里出现过的数据库/Redis 等弱口令并同步 `THOOH_DB_PW` 等变量。轮换后所有在线用户被登出，属预期。
- 被否：重写 git 历史（已被 clone/镜像，无法保证抹除，且破坏所有分支）。
- written_by: agent T-6 / version: 1 / supersedes: — / status: active

## D-25 定时任务由 mon_job 数据驱动，dump 不送样例

- 决策：`pkg/scheduler.RunSqlCron()` 启动即读 `mon_job`（T-20 已把 model 对齐到该表），表空则一条任务都不注册，
  这是「数据驱动」而非「代码写死」。dump 不送定时任务样例数据，交付后由客户按需插入。
- 理由：定时任务是运维动作，样例会随 dump 进客户库，容易变成「没人要的僵尸任务」。
- 被否：代码里写死默认任务（客户库口径不可控）；dump 送样例（同上）。
- written_by: goal 收尾 / version: 1 / supersedes: — / status: active

## D-26 模块内四层固定命名，gin 只进 api.go；模块声明收敛到一处

- 选了什么：
  ① 一个模块内部固定四层，名字不许自创：`api.go`（interface，唯一允许 import gin 的地方）、
     `service.go`（application，事务边界只在这里）、`model.go`（持久化，gorm 模型与查询）、
     `domain.go`（可选，纯业务规则与类型，零框架 import）。依赖单向：api → service → model/domain。
  ② 模块挂载声明收敛到一处 `module.go`（导出 `Module{Name, Prefix, Init}`），**【本条已被 D-31 作废，以 D-31 为准】**
     `app/admin/router.go` 的注册段由 `make module-new` 生成，标 `// codegen:modules begin/end`；
     人不再手写 import + `xxx.Init(e)` 两处。
  ③ 跨模块只许三种引用：对方导出的共享模型包（如 `modules/sys/actor`）、`common/`、`pkg/`；
     不许 import 对方 `api.go`/`service.go` 里的符号。
- 理由：现状是「加模块改两处、漏一处编译照过路由静默不存在」（20 个 `router.go`、106 处注册全靠手写），
  且 `app/admin/model` 25 个文件里 4 个 import gin——框架对象已渗到持久化层。矩阵 A1/A2 是「万能」的地基：
  加一个模块的成本必须是一处声明，纠正一处分层错误必须能被断言抓住。
- 被否：在模块里另造空 `domain/` 目录（空层只是装饰，A2 的断言会立刻把它变成噪音）；
  引入 Wire 生成 DI（当前无多实现、无生命周期，收益不抵生成物）；运行时反射扫描注册
  （编译期注册可 grep、可审、出错在编译期）。
- 代价：① 存量模块里 model 层直接做业务（如 `AddRolesByUser` 里 panic、`SaveUser` 里 defer 补偿）
  要逐个下沉到 service，`LAY001` 上线当天就有存量命中，只能进 baseline 逐条递减；
  ② ~~`module.go` 是新增文件，codegen 初版只覆盖标准 CRUD 形状，非标准模块仍手写~~（随第②条一同作废，见 D-31；实际代价是「非标准模块仍手写」这一半，仍在）；
  ③ 跨模块复用逻辑要从 api 层搬成独立包，短期出现重复代码。
- written_by: goal task-3 / version: 1 / supersedes: — / status: active
## D-27 断言落点：快域优先，前提物缺失就登记 not_applicable

- 选了什么：
  ① 断言落在 `make check` 跑得到的快域里。所以「仓库根漏进 `.go/`」判在 `platform`
     （PLT001）而不是 `build`——`build` 是慢域，`check` 跳过它，泄漏在提交时不可见。
  ② 判据的前提物不存在时，登记 `not_applicable` 并写清「等什么」，**不**判 WARN、
     不**进**账本、不**进**豁免。矩阵里 A3/A6/A7/A8/B1 五格走这条（A11 已升为 `PAGE001` 断言，不再属此列）。
  ③ 判不了的理由写在 `platform.py` 的 `WAITING` 里，跟着代码走，不和文档分家。
- 理由：`baseline.txt` 首版必须为空（「开张即免罪」是它明确禁止的用法）；`accepted.json`
  是逐条盖章用的，不该拿它收纳「以后可能能判」的格子。前提物缺失与「通过」必须分得开：
  一次 `make check` 的输出里这两件事长得一样，人就会把后者当前者。
- 被否：给未实现的断言先判 WARN 占位（WARN 会被当成「已知旧账」，而它其实是「判不了」）；
  把六格塞进 accepted.json（那是给存量缺陷盖章，不是给缺失的判据盖章）。
- 代价：`not_applicable` 会一直挂在输出里直到对应能力落地；谁想让它消失，只能真去实现能力。
- written_by: goal task-4 / version: 1 / supersedes: — / status: active

## D-28 make module-new：注册表由生成器写，块内禁手改

- 选了什么：
  ① `make module-new NAME=<name>` 生成 `modules/<name>/{api,model,router}.go`，并把
     import 与 `<name>.Init(e)` 写进 `app/admin/router.go` 的两段 codegen 块
     （`// codegen:imports begin/end`、`// codegen:modules begin/end`）。
  ② 块内禁手改：下次生成会覆盖。块外照旧由人维护。
  ③ 生成物天生过 D-26 的断言：`model.go` 不 import gin（LAY001）、`api.go` 不把
     `err.Error()` 交给客户端（ERR001）、不生成 `defer`+`recover` 兜底（TXN001）。
  ④ 生成器自己就是守卫：找不到两段 codegen 块、模块目录已存在、模块名不合规，一律拒绝并说明，
    不猜位置硬插——硬插的后果正是「编译照过、路由静默不存在」的另一种形状。
- 理由：A1 的「两处改」是这批断言里唯一靠人记性的一环，MOD001/MOD003 只能事后报，
  不能在落笔时拦。把注册交给生成器，就把「漏一处」从流程问题变成不可能事件。
- 被否：运行时反射扫描自动注册（编译期可见的注册表可 grep、可审，反射把错误推到启动时）；
  引入 `module.go` 声明文件 + 代码生成注册表（多一层生成物，收益与 ① 相同而文件更多）。
- 代价：① codegen 只覆盖标准 CRUD 形状，非标准模块仍要手写，手写时仍要自己写进 codegen 块；
  ② 块内被手改后生成器会覆盖，改动会静默丢失——所以 `modules/AGENTS.md` 里明写禁手改；
  ③ 生成器不建表、不写 dump、不生成菜单，那三件事仍由 MIG001/MENU001 事后判。
- written_by: goal task-5 / version: 1 / supersedes: — / status: active
## D-29 前端产物即契约：源码不可得，用版本戳把产物对回构建源

- 推荐方案（2026-11-20 采纳）：`web/` 产物即契约。在 web 侧写一份版本戳（`web/admin/BUILD.txt`：
  构建源 commit 或「不可知」+ 首次入库 commit + UTC 时间 + 构建工具版本）。源码仓将来可选，
  不阻塞本仓交付。判据 `WEB001`（产物目录缺版本戳 = ERROR）与版本戳同一天上线。
- 替代方案与被否理由：
  ① 源码入库单仓（本仓直接收前端源码）：**不可执行**。T-42 的三处证据——本机无 `src/` 与
     `package.json`、git 全历史 0 个 `.vue`、上游 `zsvg-com/vben-web` 与 `thooh` 系列公开仓
     的路由键体系都不匹配本产物。
  ② 独立源码仓 + 产物入库：比推荐方案多一条「能重建」，但需要真实源码仓与凭据；
     拿到即升级为这一方案，不推翻推荐方案（两者拍的入场物相同，只是多一个上游）。
  ③ 明确不承诺前端：等于丢掉「万能后台」的界面那一半，`MENU001`（菜单↔产物键）也失去意义。
- 回滚路径：版本戳是纯新增文件，删掉即回到今天的状态；在 `WEB001` 上线之前，产物变更没有
  任何自动化守卫，回滚手段只有 `git revert` 那一笔提交。
- 落地代价：① 页面内容无源码可审、无 `.map` 可追，定位只能靠产物二分与浏览器实测；
  ② 版本戳只回答「产物对应哪个构建源」，回答不了「这行为什么这么写」；
  ③ 每次产物更新都要手工改版本戳，忘改就等于版本戳撒谎——所以 `WEB001` 上线时要同时判
  产物目录指纹，而不是只判「有没有这个文件」。
- 何时重开：拿到真实前端源码，或拿到授权按 dump 口径重建 `web/admin`。
- written_by: goal task-6 / version: 1 / supersedes: — / status: active
## D-30 部署形态：dump 是交付基线，migrate 只是补丁通道

- 选了什么：
  ① 全新库以 `thooh-go.sql` 为准：compose 用 initdb 把它挂进容器，**只在数据目录为空时执行**；
  ② 已有库的升级走 `make migrate`（`cmd/migrate`），当前只覆盖 `sys_group`/`sys_group_cate`/
     `sys_group_actor` 三张；其余表的变更要手写 `ALTER` 并同步 dump；
  ③ compose 三件里只有 `webapp` 发布宿主机端口（`"${THOOH_PUBLIC_PORT:-8080}:8080"`，`docker-compose.yml:16`）；
     `mysql:8.0` 与 `redis:7-alpine` 不发布任何端口，只在 compose 内部网络可达。
     **改事实留痕**：原文把三类服务一并说成不发布端口，与 `webapp` 的 `ports:` 相反——审计据此推翻；
  ④ 服务启动不做 `AutoMigrate`（改表是显式动作，不是副作用）。
- 理由：交付一个可复现的库状态（一份 dump），比交付一串必须按顺序执行的迁移脚本更容易在客户机
  验证——客户机只需要 docker，不需要 Go，也不需要记得跑第几步。
- 被否：把 41 张表全部塞进 `AutoMigrate`。它对索引/约束/列改类型的表达力不如手写 SQL，
  改列类型有丢数据风险，而且会与 dump 互相打脸（同一张表，两处口径）。
- 代价：① 已有库升级仍需人工判断哪些表要 `ALTER`——这个缺口已登记看板 `T-45`，本轮只登记不实施；
  ② 改了 dump 必须清数据卷才生效，而那条命令**会删库**，误操作代价极高；
  ③ `mysql`/`redis` 不发布端口，意味着本机 `go run` 连不上 compose 起的库与缓存，只能在容器里跑 `make up`；
     对外只有 `webapp` 那一个端口。
- 何时重开：客户机数量增长到「手工 ALTER 变成运维事故」时，把 migrate 扩成全量，或引入版本化
  迁移工具（那时 dump 退化成「基线快照」而不是唯一来源）。
- written_by: goal task-8 / version: 1 / supersedes: — / status: active
## D-31 放弃 module.go 声明文件，注册改由 codegen 块承担

- 决策：D-26 的第②条（模块挂载声明收敛到 `module.go`，导出 `Module{Name, Prefix, Init}`）**作废**。
  实际落地的是 `app/admin/router.go` 里的两段 codegen 块
  （`// codegen:imports begin/end`、`// codegen:modules begin/end`），由 `make module-new` 写入，块内禁手改。
- 理由：写 D-26 时假设「一处声明」必须先有一个声明文件；真正动手后看清了，注册的唯一困难是
  「漏改第二处」，而两段 codegen 块加生成器已经消除漏改，再引入 `module.go` 只是多一层生成物
  与一层间接。D-28 的被否项写的是同一结论——两条 ADR 因此互相矛盾，以本条为准（审计 2026-11-20 指出）。
- 被否：保留 `module.go` 但不让生成器写它（等于两个注册源，谁对谁错无法判）；删掉 codegen 块、只留
  `module.go`（那就得引入反射或运行期扫描才能挂载路由，错误从编译期推到启动期）。
- 代价：`router.go` 的注册段是「生成器拥有」的，人改会被覆盖——所以 `modules/AGENTS.md` 明写禁手改。
- written_by: goal 审计返工 / version: 1 / supersedes: D-26 第②条 / status: active
## D-32 证据只留最新一份：陈旧快照不许冒充现状

- 决策：`.harness/deliverables/evidence/` 只保留最近一次的 `verify-*.txt`；产生新证据时删掉旧的。
  **例外**：被看板 `evidence: path:…` 引用的那份不能删——删了 `STATE006` 会当场报「文件没了，这条 done 就没人认」。
  删之前先 `grep path: .harness/tasks/board.json`，把被引用的挑出来留。
  这条规则由 `make evidence` 自己执行（生成新证据后立刻裁掉旧的），不靠人记。
- **历史记录不可改**：`.harness/deliverables/gates/` 下的门记录被看板 `path:` 引用，删了就触发 `STATE006`；
  它们记的是「当时门禁打印了什么」，与当前事实不同是正常的，**不构成现状陈述**。
  所以拿它们去核对现状会读到过期结论——要核现状读矩阵与最新一份证据。
  旧快照在 git 历史里仍可查（`git log -- .harness/deliverables/evidence/`），不丢证据链。
- 理由：证据是「那一刻门禁打印了什么」的快照，不是现状陈述。但一个已入库、又被后续修复推翻的
  断言留在目录里，第三方 grep 到的就是一句假话——审计正是这样抓到一条被撤回的注解计数在 4 份
  旧证据里存活。**留最新 = 唯一权威，留全部 = 每个旧结论都要读者自己判断哪份算数。**
- 被否：给旧证据加「已过期」前缀或头注（快照被改就不再是快照，篡改证据比删证据更坏）；
  全删（那等于没有证据，停机判据失效）。
- 代价：中间过程的逐次数字不可在目彔里直接对比，只能翻 git 历史；因此每次结论变化都要在
  `decisions.md` 或提交信息里写明「从什么改到什么、为什么」。
- written_by: goal 审计返工 / version: 1 / supersedes: — / status: active

## D-33 STL006 保持 WARN，与 T-9 同批决定（不升 ERROR）

- 决策：`STL006`（`r.Static()` 挂载目标不存在）对 `/profile → ./static/images` 这一条**保持 WARN 档**，
  不升 ERROR。判据与现状的差距是刻意的，不是欠账。
- 理由：目录该不该存在取决于「上传文件落本地磁盘还是对象存储」，那是 T-9 的待决问题，属使用者的
  决定。升 ERROR 等于替使用者做了决定——门禁不该在业务取舍没定之前替人拍板。2026-12-04 使用者裁决：
  「先跳过，跟 T-9 一起决定」。裁决原文记在 `deliverables/gates/20261204T163057Z-platform-contract.md`
  第 5 节。
- 因此 T-53 的验收是 **5/6 而不是 6/6**：`LAY001`（4 条）与 `TXN001`（1 条）清到 0 并升 ERROR，
  `STL006` 明确留给 T-9。门记录与看板都这么写，没有把「留着」说成「修好了」。
- 被否：① 升 ERROR（替使用者决定上传落点）；② 建 `static/images/.gitkeep` 入库（等于提前执行 T-9 的
  推荐方案①，但使用者当时明确不愿提前选）；③ 启动时 `os.MkdirAll` 自动建目录（同①，只是更隐蔽——
  目录不进仓库，但运行时行为已经默认了本地磁盘）。
- 何时重开：T-9 裁定之后。选①本地磁盘 → 建目录并升 ERROR；选②对象存储 → 删挂载点，STL006 自然消失。
- written_by: goal T-53 / version: 1 / supersedes: — / status: superseded-by-D-34

## D-34 STL006 分两类：构建产物缺失判 ERROR，运行时上传目录缺失是正确状态

- 决策：推翻 D-33（那条写「STL006 保持 WARN，与 T-9 同批决定」）。STL006 改成两类：
  ① 构建产物（`web/admin`、`web/mobile/static`、`favicon.ico`）缺失 → **ERROR**（路由真的取不到东西）；
  ② 运行时上传目录（`static/images`，登记在 `platform.RUNTIME_DIRS`）缺失 → **不报**；
  被 git 跟踪才是 ERROR（上传文件会随提交进仓库）。
- 理由：D-33 的前提是「`./static/images` 缺失 = 死路由」，而那句是**假的**。gin v1.9.1
  `context.go:606` 的 `SaveUploadedFile` 里有 `os.MkdirAll(filepath.Dir(dst), 0750)`——首次上传
  就把目录建出来；`app/admin/api/tools/upload_dir_test.go` 用真实 gin 跑了一遍并把结果钉住。
  一条说谎的断言比没有断言更坏：它让人去修一个不存在的故障，修完下一轮还会被再报。
  所以真正该修的是断言，不是代码，也不是判据。
- 连带：T-53 的验收从「5/6」变回 **6/6**——LAY001/TXN001/STL006 三条都清到 0 且都判 ERROR。
  目标判据 5 因此字面成立，不需要改判据。
- 被否：① 保持 D-33 的 WARN 档（等于承认一句假话，且真的死路由也只报警告）；
  ② 建 `static/images/.gitkeep` 入库（把上传目录塞进版本库，用户文件会污染仓库）；
  ③ 启动时 `os.MkdirAll`（Gin 已经在 `SaveUploadedFile` 里做了，重复一遍是噪声）。
- 代价：`RUNTIME_DIRS` 是一张需要人维护的表。漏登记一个运行时目录 → 它的缺失会被判成 ERROR
  （噪音）；把构建产物错登记进去 → 它缺失时不再报警（漏拦）。两种情况都由「表里每条要写理由」
  这句话约束，属人判——但比「猜路径名」可查。
- 何时重开：T-9 若改选对象存储，`/profile` 这条挂载会被删掉，`RUNTIME_DIRS` 里那一项同时删。
- written_by: goal 2026-12-05 审计返工 / version: 1 / supersedes: D-33 / status: active

## D-35 三种租户隔离模型都支持：契约唯一，策略是租户级字段

- 决策：`row`（共享表 + `tenant_id`）、`schema`（每租户一个 schema）、`db`（每租户独立实例）
  三种都支持，共用一个 `tenant.Resolver` 接口（ctx 取租户 → 返回已绑定的 `*gorm.DB`）。
  隔离模型是**租户级字段** `ctl_tenant.isolation`，**不是全局配置**——一份部署同时服务三种租户。
  默认 `row`。设计见 `specs/saas-platform.md` §3。
- 理由：全局配置会让「三种都支持」退化成「三种部署」，而使用者要的是一份代码同时伺候小客户与
  独库大客户。把差异关进 resolver 一个文件，业务代码只见 `db` 不见策略，才有机会只写一遍。
- 被否：① 只做 `row`（独库客户的合规要求直接落空，且将来迁移是重写）；② 全局配置三选一
  （部署数 ×3，版本漂移无法收敛）；③ 用 `sys_corp` 当租户表（它是公司档案，语义不同，混用后
  「组织」与「隔离维度」再也分不开）。
- 代价：三种策略 = 三套迁移路径，且 `row` 要求 42 张表走 expand-contract 两阶段；resolver 是
  所有业务 DB 访问的单点，它错了就是全站越权。真实工作量：`mysql.MysqlDb()` **254 处、38 个文件**
  必须收敛到 resolver，收敛之前 `row` 等于没做。
- 何时重开：`row` 的 254 处收敛后若发现 schema/db 两档在一年内没有真实租户，按 A8 的口径
  （无第二个真实需求不承诺）把两档降级为「保留接口、不实现加载器」。
- written_by: goal saas-plan / version: 1 / supersedes: — / status: active

## D-36 三种插件形态都支持：同一份 manifest，三个加载器

- 决策：`build`（编译期注册表，仓内 `modules/<name>/plugin.go`）、`process`（仓外二进制 + HTTP
  契约）、`meta`（元数据驱动 CRUD）三层都支持，共用 `plugin.Manifest` 与租户级开关表
  `ctl_tenant_plugin`。设计见 `specs/saas-platform.md` §4。
- 理由：三层不是并列选项，是同一契约的三个加载器——「租户能开哪一层」由套餐决定，而不是由
  部署决定。没有统一 manifest，三层就是三套互不兼容的扩展点，第三方的插件永远只能服务一层。
- 被否：① `plugin.Open`（.so）作为主路径：要求插件与宿主完全相同的工具链与依赖构建、不支持
  Windows、**无法卸载**——三条都与「租户级开关」直接矛盾，所以进程外才是能落地的形态；
  ② 只做 `meta`（第三方插件无法接入）；③ 只做 `build`（客户自助配置落空）。
- 代价：三种加载器 = 三种故障模式（编译期冲突、进程崩溃/超时、元数据非法），manifest 成为兼容面，
  改它要按契约变更走（版本比对 + 不兼容拒绝加载）。
- 何时重开：`process` 层若半年内没有仓外插件接入，按 A8 口径降级为「只留契约与健康检查」。
- written_by: goal saas-plan / version: 1 / supersedes: — / status: active

## D-37 「支持 UI 库」= 后端出 UI 元数据契约，不改前端源码归属

- 决策：后端提供 `GET /api/ui/schema?resource=<key>`，返回 `list`/`form`/`perms`/`dicts` 四段 +
  `schemaVersion`，来源是 `tool_form`/`tool_code_field`/`tool_dict`/`sys_menu`/`sys_api_rule`，
  Redis 缓存 + 元数据写后按 resource 失效，`tests/ui-schema/` 放 golden fixture 由 `UIS001` 比对。
  设计见 `specs/saas-platform.md` §5。
- 理由：`web/` 只有构建产物、git 全历史 0 个 `.vue`（矩阵 B1 已裁定「产物即契约」）。在本仓能
  落地、能断言的只有契约侧；把前端源码搬进来是另一件事（会改变整个仓库形态），不夹在这一轮。
- 被否：① 把前端源码纳入本仓（推翻 B1，需先解决源码仓与版本戳，工作量与风险都不在本轮范围）；
  ② 只写组件清单文档（无契约、无断言，等于没有能力）；③ 让前端直连元数据表（表结构变成对外契约，
  改列即破坏前端）。
- 代价：**前端渲染一致性判不了**，B5 登记 `not_applicable`——契约能钉住形状，钉不住渲染。
  `schemaVersion` 不兼容变更要保留旧版一个周期，缓存失效漏一处就是前端读到旧形状。
- 何时重开：前端源码入仓（B1 重开）时，B5 从 `not_applicable` 改成真断言。
- written_by: goal saas-plan / version: 1 / supersedes: — / status: active

## D-38 本轮只出规划，不写实现

- 决策：本轮交付 = `specs/saas-platform.md` + 矩阵新增 A12/A13/A14/B5 四格（都登记
  `not_applicable` + 理由）+ 看板 T-55..T-62 + 本四条决策。**不写代码、不加断言**。
- 理由：四件事各自都够一轮改动，且顺序有硬依赖（控制面 → 隔离 → 插件基座 → 元数据插件 →
  进程插件 → UI 契约 → 计费）。按硬规则 10「一次只做一类改动、一个任务一棵树」，先有格子与
  任务，再按阶段开树——否则第一次提交就会同时动 model、迁移、中间件与 20 个 router。
- 被否：① 直接落 `row` 策略（254 处调用点一轮改不完，中途的树既不能合也不能丢）；
  ② 先写断言再落能力（判据依赖 resolver 与 `TenantID`，字段不存在时断言只能猜，等于制造假话）。
- 代价：矩阵里多出四格 `not_applicable`，停机条件暂时不因它们收紧。**这四格还没进运行输出的
  「判不了」聚合**——那个聚合由各 scope 的 `WAITING` 声明驱动，而 `scopes/platform.py` 已在
  `BUDGET001` 的 300 行额度上（加了四行就报 304 行）。为了过检查调大额度等于把新欠盖章，
  所以选择不登记，并在矩阵格子里写明原因；登记随 T-56 把 platform 域拆开一起做。
  这是「文档说了、门禁看不见」的真实缺口，不是通过。
- 何时重开：T-56 开工时，A12 的「判定」从 `not_applicable` 换成 `TEN001`–`TEN003`。
- written_by: goal saas-plan / version: 1 / supersedes: — / status: active

## D-39 P1 拆成四段：六条硬约束必须先于控制面

- 决策：原 P1（控制面 + `row` 策略 + 租户中间件）拆成 P1a `ctx 贯穿`（T-64）、P1b 登录与缓存键的
  租户化（T-65）、P1c 控制面 + `row`（T-56，等待 T-64/T-65/T-66）、P1d 索引基线（T-66）。
  P1b 不依赖控制面，可单独先合。
- 理由：拿代码逐条对完之后，`specs/saas-platform.md` §11 的六条硬约束里有四条必须在写控制面之前解决，
  否则写出来的 resolver 没有调用点：① `WithContext` 全仓 **0** 处，`sysUser.go:127` 的签名连 ctx 都没有；
  ② 三处 `Where("username = ?")` 在共享表里必然串号，而 `username` 无唯一索引——这是越权登录，不是功能缺口；
  ③ 密码重试计数键是 `PwdErrCntCacheKey + username`，A 租户能锁死 B 租户同名用户（跨租户 DoS）；
  ④ 全库只有 2 个二级索引（都在 `sys_api_rule` 上），41 张表零索引，加 `WHERE tenant_id = ?` 后每条 SQL 全表扫。
- 被否：① 保持一段 P1——254 处调用点 + 登录 SQL + 缓存键 + 中间件顺序 + 索引一起改，那棵树既不能合也不能丢；
  ② 先写控制面再补 ctx——resolver 写完没有调用点，新门空转，验收只能靠「代码看起来对」；
  ③ 把 C2 与 C3 合成一个提交——一个动登录 SQL、一个动缓存键，回滚粒度不同，混在一起就只能整批回滚。
- 代价：多两棵树（T-64、T-66）与一次额外的独立提交；T-56 的等待链从 0 条变 3 条。
  另有 C5（定时任务无租户身份）仍未定：`mon_job` 要有 `tenant_id`，执行器要么跑系统租户、要么按租户迭代，
  这一条在 T-56 开工前必须裁决，否则上线当天 job 集体报错。
- 何时重开：T-65 落地后若发现缓存键改造面远小于预期（只有 6 个调用点），可把 T-66 的索引验收并进 T-56，
  少开一棵树。
- written_by: goal saas-plan / version: 2 / supersedes: — / status: active

## D-40 三条裁决：系统租户、租户进 JWT、平台运营是特殊身份

- 决策：① 定时任务的租户身份 = **系统租户** `tenant_id=0`（`ctl_tenant` 固定一行，不可删/不可登录/
  不可建用户），定时任务以 `tenant.System()` 跑，`mon_job` 不加 `tenant_id`、`mon_job_log` 加；
  ② **租户进 JWT**：`CreateToken` 加 `tenant_id` claim，`Gate` 校验「token 租户 == 解析租户」，
  不一致或缺失一律 401；③ 平台运营是**特殊身份**：新增 `ctl_platform_user` 与独立登录 `/platform/login`，
  `IsAdmin`（现判 `UserId == "u1"`）拆成 `IsTenantOwner` / `IsPlatformOperator`。
- 理由：①按租户迭代会让任务数 × 租户数线性增长，且跨租户统计类任务仍需越权——不如把越权集中成
  一个可枚举的入口（系统租户）并用断言把登记纪律钉住；②只靠 host 解析的话，同一个 token 换个子域
  就能用，租户边界等于不存在；③`u1` 在每个租户里都存在，不拆开就等于「每个租户的第一个用户都是
  平台管理员」，而且租户内超管与平台运营的权限面本来就不同（前者看本租户全部角色，后者跨租户只读）。
- 被否：① 按租户迭代（调度压力线性 + 跨租户任务仍要越权，等于两种模式都要写）；② 只靠 host 解析
  （跨租户 token 可用）；③ 保留 `u1` 硬编码（每个租户的 u1 都成超管）；④ 系统租户与租户内超管共用
  一套身份（两套权限面混成一个判据，等于没有边界）。
- 代价：系统租户把越权面从「调度压力」换成「登记纪律」——漏登记一个 job 就是全租户可见，所以配
  `TEN008`（job 必须走 `tenant.System()` 且逐个登记）；JWT 加 claim 意味着**老 token 全部失效**
  （灰度期内缺失 claim 一律 401，不做「缺字段猜默认租户」）；平台运营独立登录多一条认证路径要维护。
- 何时重开：系统租户的登记表若在 P1c 结束后超过 20 条且仍在增长，说明「任务定义是平台资产」这个
  前提不成立，应改回按租户迭代。
- written_by: goal saas-plan / version: 3 / supersedes: — / status: active

## D-41 job handler 注册表并入插件注册表；裁决 A 的落点改到 cron.go

- 决策：① `plugin.Manifest` 的注册表同时承载定时任务的 handler（`pkg/scheduler/cron.go:34-38`
  那个 `ryTask.*` 硬编码 map 退役）；② 裁决 A（系统租户）的执行落点是 `pkg/scheduler/cron.go`
  的 `RunSqlCron`，不是 `app/core/utils/job/`；③ `TEN008` 的扫描面因此是 `pkg/scheduler/`。
- 理由：`utils.Call(m, invokeTarget)` 与 `plugin.Manifest` 是同一件事——按名字找一段可执行代码。
  分开做就是两套注册机制，将来必然对不齐（一个插件注册了路由却没注册 job，或反过来）。
  另外 `app/core/utils/job/job.go` 的六个函数（`AddXxlJob`/`UpdateXxlJob`/`deleteXxlJob`/
  `startXxlJob`/`stopXxlJob`/`getGroupId`）全是空壳且无调用方，xxl-job 只注册了库自带的
  example handler——往那条线投工作是投给死代码。
- 被否：① job 与插件各留一套注册表（两套名字空间、两套启用开关，租户级开关要写两遍）；
  ② 继续用 xxl-job 作为执行器（六函数空壳 + example handler，等于从零重建且多一个外部依赖）。
- 代价：`T-58` 的范围变大（多了 job handler 注册与 `mon_job.code` 的校验）；任务定义的「平台资产」
  这个前提要重新审：`mon_job` 不加 `tenant_id` 是按「平台资产」定的，若将来租户要自定义任务，
  这个前提就不成立（D-40 的重开条件与此同源）。
- 何时重开：出现「租户自定义定时任务」的真实需求时，`mon_job` 加 `tenant_id`，
  系统租户降为「只跑平台任务」，`TEN008` 的登记表按此重划。
- written_by: goal saas-plan / version: 3 / supersedes: — / status: active

## D-42 `sys_menu` 定为平台资产，不加 tenant_id

- 决策：`sys_menu`（19 行）归平台资产，与 `sys_api`(73)、`sys_api_rule`(75)、`mon_job` 同列
  `PLATFORM_TABLES`，**不加 `tenant_id`**。「按套餐开放功能」靠 `permGate`（`sys_api_rule` 本来就是
  平台级），不靠菜单表；租户要隐藏入口只能在 `sys_role_menu` 这层做（那是租户数据）。
  `tool_dict`/`tool_dict_data` 按语义推定为租户数据（加列），标注为推定、未单独裁决。
- 理由：菜单是「代码里有哪些功能入口」的声明，与 `sys_api` 同类——随版本走，不随租户走。
  ②（加列 + 开户复制 19 行）要做 id 重映射（`pid` 父子 + `sys_role_menu` 引用），
  ③（`ctl_menu` + `tenant_menu` 两层）要改 `modules/sys/menu`、`pub`、`auth` 三处读取方。
  现在只有 19 条菜单、2 个角色，②③ 的成本要等真实需求出现才付（A8 口径）。
- 被否：② 租户数据（复制与同步成本高，且 id 重映射是易错的一段）；③ 两层（干净但三处读取方
  全改，为不存在的需求提前买单）。
- 代价：租户看不到「按自己套餐隐藏入口」这种能力；菜单改名/改图标的需求出现时，要改成 ③。
  另有边界风险：`sys_menu.component` 指向前端产物键，`MENU001` 判它——菜单成为平台资产后，
  `MENU001` 的证据基（`thooh-go.sql` 的 19 行）继续有效，不会因为多租户而失真。这一条是选 ①
  的额外收益，选 ② 的话 dump 只代表默认租户，`MENU001` 会悄悄失去意义。
- 何时重开：出现「租户要自定义菜单名/图标/顺序」的真实需求。
- written_by: goal saas-plan / version: 4 / supersedes: — / status: active
