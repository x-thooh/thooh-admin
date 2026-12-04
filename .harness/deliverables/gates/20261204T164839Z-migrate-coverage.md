# 门记录 20261204T164839Z — migrate 拆两档、README 说真话（T-45）

批次：只做一类事——**让「make migrate 覆盖面」这件事与文档一致**，并给清单补一条断言。

## 改前基准（原样摘录）

主树 `make check-all`，2026-12-04（T-53 收尾后，commit `80df555`）：

```text
0 ERROR, 11 WARN  (scopes: entry, git, commit, cmd, workflow, hooks, budget, cicd,
modules, platform, secret, stale, state, worktree, build, baseline; mode: normal)
```

`cmd/migrate/main.go` 只有一行 `AutoMigrate(&group.SysGroup{}, &groupc.SysGroupCate{},
&group.SysGroupActor{})`；README 第 56 行写着「升级已有库前先跑 `make migrate`」。

## 改后

命令：`make check-all`（树内）　退出码：0　证据：`deliverables/evidence/verify-20261204T164839Z.txt`

```text
0 ERROR, 9 WARN  (… 同域清单 …)
```

差额两条是主树本地产物（`SEC002`/`SEC005`，`.deploy/config.yaml` 不在树里）；`PLT001` 由 T-52 清掉；
`BLD002` 刷新证据后自愈。**没有新欠**。

## 1. 选的路：显式清单 + 全量开关（不是只改文档，也不是直接跑全量）

| 方案 | 为什么不 |
| --- | --- |
| 只改 README 说实话 | 文档不再撒谎，但「28 张表有 model、只有 3 张能被迁移」这个结构缺陷留着；下一次加 model 的人不会想起来手写 ALTER |
| 直接把 `AutoMigrate` 列上 28 张 | 默认档一跑就动 28 张存量表；AutoMigrate 对存量表改列类型有丢数据风险，本轮没有真库可验证 |
| **显式清单 + `-all` 开关（选它）** | 默认行为与以前逐字相同（group 三张），全量要显式；清单是唯一事实源，漏一张由 `MIG002` 当场报 |

## 2. 覆盖面与 dump 对账（契约要求的「表数 / 列数」）

| 项 | 数 | 怎么核的 |
| --- | --- | --- |
| dump 的表 | 41 | `grep -oE 'CREATE TABLE \`[^\`]+\`' thooh-go.sql \| sort -u \| wc -l` |
| 有 model 的表 | 28 | 全仓 `func (X) TableName() string` 去重（脚本数，见下） |
| migrate 清单项 | 28 | `grep -oE '&\w+\.\w+\{\}' cmd/migrate/main.go \| wc -l`（默认 3 + 全量 25 重复计入 group 三张） |
| 无 model 因此进不了清单 | 13 | `demo_link`、`demo_link_actor`、`demo_link_cate`、`demo_link_item`、`sys_corp`、`sys_corp_cate`、`sys_oss`、`sys_oss_config`、`sys_rece`、`sys_social`、`tool_dict_cate`、`tool_oss`、`tool_oss_file` |

**列数对账（这条比表数重要）**：`AutoMigrate` 认的是 model 的字段→列名映射。若映射与 dump 不一致，
跑全量时会**新增列**而不是复用已有列。逐字段核过：

- `modules/*/model.go`（清单里 22 张的主力，多数没有 `column:` 标签、靠 gorm 默认 snake_case）：
  **0 处偏差**；
- `app/admin/model` 与 `admin/demo` 独有的 6 张（`mon_job`、`mon_job_log`、`tool_code_table`、
  `tool_code_field`、`demo_single`、`demo_single_cate`）：**0 处偏差**。

也就是说：今天跑 `make migrate-all` 不会因为命名不一致而多长出列。这条是推断的边界——真库上
AutoMigrate 还会做类型/索引比对，本轮没有真库，**那部分判不了**（见第 5 节）。

## 3. 清单漂移由 `MIG002` 守

清单是手写的，一定会漂。新增断言 `MIG002`（`scope=stale`）：

- 收集全仓每个 model 的 `TableName()` 与**声明它的类型名**；
- 收集 `cmd/migrate/main.go` 里 `&pkg.Type{}` 的类型名；
- 某张表的所有 model 类型都不在清单里 → ERROR（那张表只能靠手写 DDL，`make migrate-all` 碰不到它）。

按类型名而不是表名对账，因为 migrate 里写的是类型、表名在 model 里；同一张表有多套 model
（14 张表在 `modules/` 与 `app/admin/model` 各有一套）时，任一套进清单就算覆盖。

反向样本三条：`MIG002`（清单列了别的类型）、`MIG002b`（清单里一项都没解析到——正则失效与
「清单空了」同形）、`MIG002n` 正对照。

## 4. 顺手补的两处文档同步

- `AGENTS.md` 的命令表加 `make migrate-all`：`CMD002` 当场报「Makefile 有 target 但命令表没登记」，
  这正是那张表存在的理由；
- `universal-platform.md` 的复核命令（`&pkg.Type{}` 计数）期望值 3 → 31，`PLT002` 当场抓到数字漂移。

## 5. 判不了（不冒充通过）

- **真库上的 `AutoMigrate` 行为**：类型变更、索引/约束差异、外键顺序，静态分析全判不了。本轮只验到
  「编译通过 + 列名映射与 dump 一致 + 清单覆盖完整」。要验得先 `make up`，而那属于 T-46/T-47 那一轮。
- `make migrate` 与 `make migrate-all` 的**实际执行**：都要求连得上 MySQL，本轮没起容器。验到的是
  `-h` 能列出 `-all` 开关、清单解析到 28 项、`go build ./...` 通过。
- 13 张无 model 的表：它们的 DDL 只能手写并同步 dump，本轮没碰。

## 6. 一次自己踩的坑（留在历史里，不抹）

`go build ./cmd/migrate/` 不带 `-o` 时，二进制按包名落在仓库根，23.2M 的 `migrate` 被 `git add -A`
一起提交了。已用 `git rm --cached` + `.gitignore` 补 `/migrate` 修掉（独立一条提交）。
`.gitignore` 原来只挡 `/main`——同一个坑的另一个入口，现在两个都挡。

## commit

- `195f4ed` 把 migrate 拆成默认与全量两档，README 说真话
- `2d553e0` 删掉误提交的 migrate 二进制，并加进 gitignore
