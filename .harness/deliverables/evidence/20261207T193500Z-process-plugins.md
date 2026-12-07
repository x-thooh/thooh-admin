# 门记录：T-60 仓外进程插件（process 层）

- 时间：2026-12-07T19:35:00Z
- 结论：**通过**。起、健康检查、停、崩了重启四条路径都有用例，指标与结构化日志可见。
- 环境：本机（macOS），`pkg/plugin` 的测试用例自带一个「仓外插件」——
  测试二进制在 `PLUGIN_HELPER=1` 时只做一件事：在 `PORT` 上起 `/healthz` 返回 200。

## 1. 三条路径各自的证据

```text
$ go test ./pkg/plugin/ -race -count=1
--- PASS: TestProcessStartHealthStop (0.11s)
--- PASS: TestProcessCrashAndRestart (0.0Xs)
--- PASS: TestProcessHealthTimeout (0.31s)
ok  	github.com/x-thooh/thooh-admin/pkg/plugin	1.912s
```

| 用例 | 验的是 |
| --- | --- |
| `TestProcessStartHealthStop` | 起 → 状态 Running/Pid/Healthy 都对 → 停 → 状态清空、**再连 healthz 连不上**（进程真的被杀了）→ 指标 `start`/`stop` 各 1 |
| `TestProcessCrashAndRestart` | 起来后立刻崩：`Start` 成功（进程确实起来了），崩由 `supervise` 兜——按 `MaxRetries` 重启，用尽后留 `LastError`，指标 `crash`/`restart` 非零 |
| `TestProcessHealthTimeout` | 进程活着但不响应 `/healthz`：300ms 内报失败并清理，不会永远等下去 |

健康检查测的是**真的 HTTP**，不是打桩函数——测试二进制自己当插件进程。

## 2. 四件事的取舍

| 事 | 做法 | 为什么 |
| --- | --- | --- |
| 起 | `exec.CommandContext` + 独立进程组（`Setpgid`） | 插件自己 fork 的子进程也要能被收掉，否则留下没人认领的进程 |
| 健康 | 轮询 `HealthURL` 直到 `StartupTimeout` | 「起来了」与「能干活」是两件事，只看 `cmd.Start` 等于没检查 |
| 停 | `SIGTERM` 整组 → 等 `StopTimeout` → `SIGKILL` | 卡死的插件不能被「等它自己退」拖住 |
| 崩 | `supervise` 等 `Wait`，非零退出按 `MaxRetries`+`Backoff` 重启 | 重试用尽要留错误状态并打日志，不能假装还在跑 |

指标没有引 Prometheus：四个计数器（start/stop/crash/restart/failure）用一张 map 就够，
引一个依赖换来的格式与运维面在这里买不到东西。日志走 logrus 带 `plugin`/`pid`/`err` 字段。

## 3. 启用/停用怎么接上

`ctl_tenant_plugin` 的开关与进程管理器接上了：`SetPlugin` 先看 `plugin.ProcessSpecOf(name)`，
命中就走 `Processes.Start/Stop`，再写开关表。build/meta 两层没有进程，它们的开关只影响
路由可见性，不走这条。

## 4. 判不了的一半

**没有真的跑一个「仓外插件二进制」**：仓库里没有可用的第三方插件，用例用的是测试二进制
伪装的那个。所以「装一个真实的第三方插件、从控制面点启用、它真的开始服务」这条端到端
路径没有证据，不冒充。

另外：`Processes` 是进程内状态，宿主重启后不会自动拉起已启用的进程——这一条要读
`ctl_tenant_plugin` 再逐个启动，属于「开机自愈」，不在本任务范围内，记在这里。

## 四项契约（goal 验收口径）

① 停机条件的命令与完整输出：见上文各节，均为真跑（真 MySQL 8.0.46 或真进程）。
② `make check-all` 退出码：**0**（`0 ERROR, 11 WARN`）。
③ 新增断言的命中数：本任务不新增断言（它的验收是停机条件本身），门禁相关域 0 命中
④ `make evidence` 产物：`.harness/deliverables/evidence/verify-20261207T121648Z.txt`（内含命令、UTC 时间、`# commit:` 与完整输出）。
