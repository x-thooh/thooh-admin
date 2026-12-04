# 门记录 20261204T054522Z — worktree 域的事实源改成 git（T-50）

批次：只做一类事——**修一条扫错地方的断言**。`trees_of()` 的事实源从
「`<主树>-wt/` 目录清单」改成 `git worktree list`；布局目录里的残骸另判；四条反向样本。

## 改前基准（原样摘录）

主树 `make check`，2026-12-04（T-49 收尾后，commit `29bd9e0`）：

```text
0 ERROR, 43 WARN  (scopes: entry, git, commit, cmd, workflow, hooks, budget, cicd,
modules, platform, secret, stale, state, worktree, baseline; mode: normal)
```

## 改后

命令：`make check`（树内）　退出码：0　证据：`deliverables/evidence/verify-20261204T054522Z.txt`
（`# commit: b4f92aa`）

```text
0 ERROR, 40 WARN  (… 同上域清单 …)
```

差额 3 条与 T-48 同源（`SEC002`/`SEC005`/`PLT001` 是主树本地才有的东西），**没有新欠**。

## 修的是什么

`trees_of()` 只列布局约定目录 `<主树>-wt/`。那个目录当时是空的，`run()` 见空即
`return`——于是 `~/Sites/github.com/x-thooh/.wt/` 下两棵 pi 会话建的真树从没进过门禁，
39 天里每一轮都是「0 ERROR」。两层原因：事实源选错（布局约定说明不了别人把树建在哪）
+ 扫到 0 个样本静默通过（断言坑 #2 的另一副面孔）。

改法：`all_trees()` 读 `git worktree list --porcelain`，主树之外的每一棵都判；
`<主树>-wt/` 下的目录再扫一遍，凡不是 git 认的工作树报 `WKT003`（残骸或开树没做完）。
`all_trees()` 落在 `scopes/worktree.py` 而不是 `wt.py`：后者当时正好 300 行
（`scripts` 档额度），额度决定代码放哪儿，不是装饰。

## 反向验证（这次修复本身要能报）

| 验的什么 | 怎么验 | 结果 |
| --- | --- | --- |
| 断言会报 | `make selftest` 的 `WKT002x`（布局之外的树、看板无任务）+ `WKT004x`（分支 `pi/<id>`）+ `WKT003c`（残骸目录） | 三条都报 |
| 不会永远报 | `WKT00n5`（布局之外但三边对齐） | 不报 |
| 真仓库上也报 | `git worktree add -b pi/reverse-t50 ~/.wt/reverse-t50` 后 `make check` | `ERROR worktree … WKT002 树 reverse-t50 在看板里找不到对应的任务`，撤树后回到 0 ERROR |

自测时自己踩了一个坑：`all_trees()` 的第一版只在遇到下一条 `worktree` 行时才 flush，
最后一棵树永远丢——单树场景下恰好全丢。`make selftest` 里九条 worktree 样本
当场变成「不符合」，`WKT002x` 是其中一条；修法是在循环外补一次 flush。

## 判不了（不冒充通过）

- 树建在别的机器上、别的工作区之外：`git worktree list` 只看本仓库的注册表，这条本来就判不了。
- 「忘了开树」仍是人守（`AGENTS.md` 硬规则 10 的最后一句）。
- `cicd` 域新增的「远端是否启用 Actions」判不了条目，与本批无关，照旧登记 `not_applicable`。

## commit

- `b4f92aa` worktree 域改读 git worktree list：布局之外的树不再隐形
