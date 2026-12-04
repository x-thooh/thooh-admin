# 门记录 20261204T053504Z — 补不依赖本机的执行点（T-49）

批次：只做一类事——**给门禁补一个绕不过去的执行点**。一个工作流文件、一个新域
（`scope=cicd`，四条断言）、`AGENTS.md` 硬规则 15、对照表第 15 行、`.gitignore` 一行。

## 改前基准（原样摘录）

主树 `make check`，2026-12-04（T-48 收尾后，commit `01b6910`）：

```text
0 ERROR, 43 WARN  (scopes: entry, git, commit, cmd, workflow, hooks, budget, modules,
platform, secret, stale, state, worktree, baseline; mode: normal)
```

## 改后

命令：`make check`（树内）　退出码：0　证据：`deliverables/evidence/verify-20261204T053504Z.txt`
（`# commit: cc2d896`）

```text
0 ERROR, 40 WARN  (scopes: … same … , cicd, …)
```

差额 3 条与 T-48 同源、与本批无关：`SEC002`/`SEC005`（`.deploy/config.yaml`，库里没有）
与 `PLT001`（仓库根 `.go/`，任务树是干净检出）。**没有新欠**。

## 三边对账（文档说的 / 脚本做的 / 文件实际）

| 说的 | 哪一行 | 实际 |
| --- | --- | --- |
| `AGENTS.md` 硬规则 15：远端跑同一条 `make check` | 硬规则列表末尾 | `.github/workflows/verify.yml` 的 `run: make check` |
| `.harness/specs/standards.md` 第 15 行：CICD001–CICD004 | 规则 ↔ 断言表 | `scopes/cicd.py` 的 `REFLECT`，`hooks` 域逐条对账（HOOK003 已验：登记了不报 = 假账） |
| 反向样本 | `cases/cicd.py` 六条（4 违规 + 2 正对照） | `make selftest` 全绿，覆盖 16 域 / 16 语料文件 / 缺口 0 |

## 怎么跑、什么时候跑、怎么验证装好了

- **怎么跑**：`make check`（本地与远端同一条命令）；CI 里再加 `make selftest`。
- **什么时候跑**：`push` 到 `main`、任何 `pull_request`、以及手工 `workflow_dispatch`。
- **怎么验证装好了**：三层，越靠下越硬——
  1. `make selftest` 的六条样本（断言本身会报）；
  2. **在真实仓库上做反向测试**：`mv .github/workflows/verify.yml /tmp/` 之后 `make check`
     报出 `ERROR cicd .github/workflows:1 CICD001 没有工作流`，恢复后回到 0 ERROR；
  3. **干净克隆**：`git clone --branch task/T-49` 到 `/tmp/ci-clone`，`make check` 退出码 0
     （0 ERROR / 41 WARN，多出的一条是 `HOOK006`「新克隆没装钩子」——它是 WARN 也正是设计如此）。
     这一步同时证明了「CI 里没有本机的 `.deploy/`、`.go/`、钩子，门禁仍然绿」。

## 一个差点漏掉的坑：`.gitignore` 的 `.*` 会把 `.github` 吃掉

工作流写完之后 `git status` 里根本看不见它——`.gitignore` 第 23 行的 `.*` 连 `.github/` 一起
忽略，`!.harness` 那种豁免没给它。若只按磁盘判，`CICD001/002/003` 全绿而远端永远不会跑，
两边都觉得自己是对的。所以补了 `!.github`，并加第四条断言 `CICD004`：工作流文件没被 git
跟踪就报 ERROR（没有 git 时 WARN + 判不了）。样本见 `cases/cicd.py` 的 `CICD004` 与
`CICD00n`/`CICD00m`（后两条在临时仓库里 `git add` 过，才算正对照）。

## 判不了（不冒充通过）

- **`actionlint` 没装**：这份工作流 GitHub 会不会接受，本地判不了。能做的是 YAML 解析通过、
  步骤清单与预期一致（`checkout` → `setup-python` → `make check` → `make selftest`），
  以及一次干净克隆把门禁跑通。
- **远端是否启用 Actions、是否把它设成合并必需**（branch protection）：仓库外的事实，
  `scope=cicd` 每次运行都会登记 `not_applicable`。第一次 push 之后要有人去看一眼 Actions 页面，
  这条属人判。
- 新克隆里 `make` 被 mise 拦住（`mise.toml` 未信任，`mise trust` 前 `make check` 直接退出）：
  这是本机 mise 的行为，CI 上没有 mise。它顺手证明了 T-52 记的那件事——`mise.toml` 对
  执行环境的影响比它看起来大。

## commit

- `cc2d896` 补 CI 执行点：工作流跑同一条 make check，并给 cicd 域四条断言
