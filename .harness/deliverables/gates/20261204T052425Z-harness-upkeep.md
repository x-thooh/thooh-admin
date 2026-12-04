# 门记录 20261204T052425Z — .harness 例行维护（T-48）

批次：只做一类事——**状态层的例行维护**（孤儿任务树、证据台账、派生索引、看板），
过程中撞到两条断言的读法错误，一并修在同一个任务树里、各自一条提交。

## 改前基准（原样摘录，未存证据）

主树 `make check-all`，2026-12-04T05:08Z：

```
0 ERROR, 43 WARN  (scopes: entry, git, commit, cmd, workflow, hooks, budget, modules,
platform, secret, stale, state, worktree, build, baseline; mode: normal)
判不了（7）: A3, A6, A7, A8, B1, A10, C1
```

工作区干净（`git status --porcelain` 空）。**改前没有 `make evidence`**：盘点阶段先要数字，
这一条是那次的缺漏，不是「证据不重要」。

## 改后

命令：`make check-all`　退出码：0　证据：`deliverables/evidence/verify-20261204T052425Z.txt`
（`# commit: 260f5cb`，工作区干净）

```
0 ERROR, 40 WARN  (39 条与改前同源 + 措辞不变；见下「逐条差额」)
```

## 逐条差额（不给计数，给归属）

43 → 40，三处差额逐条点名：

| 少掉的 | 原因 |
| --- | --- |
| `secret SEC002` `.deploy/config.yaml:46` xxl-job.job_upass | 该文件 gitignore 排除，任务树里不存在。**不是修好了**——主树跑仍然会报，见下文「没做的」 |
| `secret SEC005` `.deploy/config.yaml:15` 两个高熵键 | 同上 |
| `platform PLT001` 仓库根出现 `.go/` | 模块缓存只在主树里有（`mise.toml` 的 GOPATH 指进仓库），任务树是干净检出。**不是修好了**——根因登记在 T-52 |

剩余 40 条与改前同源：ERR001 26、LAY002 8（accepted 内）、LAY001 4、TXN001 1、STL006 1。

订正（2026-12-04 复核，同一轮内）：这张表原先写的第三条是 `HOOK006`，那是笔误。当时的实况是
**主树 43 / 任务树 41**：任务树少了 SEC002、SEC005、PLT001 三条（都是主树本地才有的东西），
同时多了 HOOK006 这条假阳（+1）。`HOOK006` 修掉之后任务树 41 → 40，主树那 43 条一条没动。
所以「43 → 40」不是「修好了三条」，是「三条本地产物看不见 + 一条假阳被修」——两种都不算修好，
只有前者是环境差，后者是断言错。

## 这一批实际做了什么

1. **撤掉 2 棵孤儿任务树**（`~/Sites/github.com/x-thooh/.wt/thooh-admin-pi-20261202-224507-880n`、
   `...-20261203-205114-qmee`）：两棵都干净，对应任务 T-43 已 done；
   `e95ce80`（订正证据里的菜单行数）已合进 main，`e5731de`（开树 T-43：看板划 doing）没合但它
   只翻了看板、内容已被主树取代。分支 `pi/*` 两条**保留**——删分支是另一件事，本轮没被授权。
2. **`make evidence` 的裁剪规则改成扫四处**（看板 / `deliverables/gates` / `memory` / `specs`）：
   原来只 grep `board.json`，于是把门记录正文点名的证据当陈旧文件删了。现场实测：新规则
   保留 8 份被点名的、裁掉 1 份没人引用的（`verify-20261204T052039Z`，它确实被新证据取代）。
3. **新断言 `STATE009`**：被点名的 `verify-<UTC>.txt` 必须还在；一条点名都没有也报 WARN。
   它一上线就报出 9 处断链——8 处从 2026-10-28（`836b76d`）起就断了，39 天里门禁一路 0 ERROR。
   9 份证据全部从 `836b76d^` / HEAD 取回，不是「找不到就算了」。lessons 记 L-27。
4. **`HOOK006` 读错文件**：修 `hooks_path()` 的路径解析（落在 `gitenv.config_file()` 一处），
   反向样本补任务树形态的正对照 `HOOK006w`。
5. **`make index`** 重算 INDEX；看板登记 T-48~T-51 并按影响面排序。

## 上升归因

无新增欠账。`STATE009` 上线前的 9 处断链算「存量被新断言照出来」，不是这次改出来的——
其中 8 处早于本轮 39 天，`verify-20261203T131330Z.txt` 是本轮 `make evidence` 当场删的（已取回）。

## 没做的（写清楚，不许当通过）

- `.deploy/config.yaml` 的 SEC002 / SEC005：那是主树上的本地部署配置，任务树里根本看不到，
  所以「改后 40 条」不等于「修好了 3 条」。要处置得在主树单独一轮（换环境变量或随机值）。
- `pi/*` 两条分支还留着。
- `mise.toml` 把 `GOPATH` 指到 `{{config_root}}/.go`，与 `Makefile` 钉死的 `$HOME/.go` 相反；
  `PLT001`（仓库根出现 `.go/`）的根因就是它。登记在 T-52。
- 41 条 platform WARN 一条没动：T-51。

## commit

- `336c490` 开树 T-48：看板划 doing、INDEX 按树内磁盘重算
- `c162854` 给证据引用补一条断言，并取回 9 份被裁剪规则删掉的证据
- `260f5cb` 钩子装机断言改读主仓 config：任务树里不再误报 HOOK006
- 本记录与其后的看板收尾：见 `git log -- .harness/deliverables/gates/20261204T052425Z-harness-upkeep.md`
