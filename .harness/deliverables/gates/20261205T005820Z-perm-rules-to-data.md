# 门记录 20261205T005820Z — 权限规则搬到数据侧（T-47）

批次：只做一类事——**把「哪个请求要哪个权限」从 Go 手写表搬进数据库**，并让门只认数据侧。

## 改前基准（原样摘录）

主树 `make check-all`，2026-12-04（T-46 收尾后，commit `cfee76a`）：

```text
0 ERROR, 13 WARN  (scopes: entry, git, commit, cmd, workflow, hooks, budget, cicd,
modules, platform, secret, stale, state, worktree, build, baseline; mode: normal)
```

`app/core/routers/perm.go` 里三张 Go 表：`guardResources`（命名空间+资源 → 权限前缀）、
`selfServicePrefix`（自助白名单）、`permOverride`（点名覆盖）。新增一个受保护资源必须同时改代码，
漏改就是**静默不设防**——`sys_api` 只有 `perm` 字符串，回答不了「这个接口要什么权限」。

## 改后

命令：`make check-all`（树内）　退出码：0　证据：`deliverables/evidence/verify-20261205T005820Z.txt`

```text
0 ERROR, 10 WARN  (… 同域清单 …)
```

差额是主树本地产物（`SEC002`/`SEC005`/`PLT001`）与 `BLD002`。**没有新欠**。

## 1. 表结构：新表 `sys_api_rule`（使用者裁决）

```sql
sys_api_rule(id, apiid, method, path, notes, crtim, uptim)
  UNIQUE KEY uk_method_path (method, path)
  KEY idx_apiid (apiid)
```

三个设计点与代价：

| 决定 | 为什么 | 代价 |
| --- | --- | --- |
| 新表而不是给 `sys_api` 加列 | 一个权限码对应**多条**路由：`system:user:edit` 实测管 9 条（POST/PUT `/sys/user`、`/system/user` 及其子路径）。加列一行只能放一个 path | 多一张表、多一次 join |
| 存 `apiid` 而不是 `perm` 字符串 | `sys_api` 是权限字典，改权限码只改一处 | 规则表不能单独读懂，得 join |
| 路径按段匹配，`:param` 吃一段 | `/sys/user` 是 POST（新增）、`/sys/user/:ids` 是 DELETE（删除），前缀比会把两者混成一个 | 段数不同就不匹配，规则要按真实注册路径写 |

## 2. 种子数据：75 条，只填当前守着的 9 个资源

生成方式不是手抄：解析全部 router.go 拿到 122 条写路由，对每条跑**旧的** `requiredPerm` 逻辑，
算出它原本该要什么权限，再落成规则行。这样「迁移后不回归」是构造出来的，不是碰巧。

- 75 条有规则（`system:*:edit` / `:remove` / `:password` 三种）；
- 47 条沿用旧行为「不拦」（`/monitor/*`、`/tool/*`、`/pub/*`、`/auth/*`、`/common/*`、
  `/system/userprofile*`、`/mon/*`）——它们在表里**没有行**，与旧代码同样不拦；
- 其余 38 条 `perm`（`query`/`list`/`avtag` 与 demo/bpmbus）没有路由归属，**空着**：
  空着比填错安全，填错等于给一条没人验证过的规则盖章。

## 3. 门的三个变化

| 变化 | 细节 |
| --- | --- |
| 规则来源 | `sys_api_rule JOIN sys_api`，30 秒缓存（`rulesTTL`），改规则不用重启 |
| 读不出来就拒绝 | 规则表为空或查不动时，**写请求一律拒**并打日志（`权限规则不可用，请联系管理员`）。不退回旧 Go 表——那会让「表没迁移」变成静默不设防 |
| 只拦写方法 | 加载规则前先判方法：规则表缺失时只该让写接口停摆，不该把整个站点的读也一起拒掉（第一版就是这个错，实测 `GET /` 被 500 打回，当场改掉） |

`guardResources` / `selfServicePrefix` / `permOverride` 三张 Go 表**全部删除**：自助接口没有规则行，
「不设防」成为一个显式的空，而不是靠前缀白名单猜出来的。

## 4. 迁移 up / down（可逆，实测过）

```text
make migrate-rules       # up：建表 + 75 条种子（76 条语句）
make migrate-rules-down  # down：DROP TABLE（1 条语句）
```

SQL 是唯一事实源：`cmd/migrate/sql/20261204_sys_api_rule.{up,down}.sql`，`cmd/migrate -rules=up|down`
逐条 exec。为什么不走 AutoMigrate：这张表有唯一键与注释，AutoMigrate 表达不了「up 与 down 成对」，
而回滚路径必须存在。

实测（真容器 mysql:8.0，dump 初始化 42 张表）：

```text
DROP TABLE sys_api_rule → 表存在=0
make migrate-rules      → 76 条语句，表存在=1，规则 75 行
make migrate-rules-down → 1 条语句，表存在=0
make migrate-rules      → 76 条语句，规则 75 行（再 up 一次仍正确）
```

## 5. 权限矩阵不回归（真库实测，42/42 一致）

方法：把 **main 的旧二进制**与**本树的新二进制**同时起在两个端口，连同一个库、同一份 redis 会话，
对 21 条路由 × 2 个账号（`admin` / `zl`，后者只有 bpmbus 权限）逐条比对 `code` 与 `msg`。

```text
admin POST   /sys/user                  (500,username 必填…)  (500,username 必填…)   ✓
admin DELETE /system/user/nope          (200,操作成功)          (200,操作成功)          ✓
admin PUT    /system/user/resetPwd      (200,操作成功)          (200,操作成功)          ✓
admin GET    /sys/user?pageNum=1        (200,成功)             (200,成功)             ✓
zl    POST   /sys/user                  (500,没有权限执行该操作)    (500,没有权限执行该操作)    ✓
zl    DELETE /sys/menu/nope             (500,没有权限执行该操作)    (500,没有权限执行该操作)    ✓
zl    DELETE /monitor/job/nope          (500,系统繁忙…)          (500,系统繁忙…)          ✓
zl    PUT    /tool/gen                  (200,操作成功)          (200,操作成功)          ✓
…
一致 42/42
```

两条要点：`admin` 走 `IsAdmin→*:*:*` 短路，`zl` 在 9 个资源上全被拒（与旧行为一致）；
`/tool/*` 与 `/monitor/*` 两个账号都不设防（旧行为同样如此，不是本轮新开的口子）。

另做一次**冷启动 + 表缺失**实测：`DROP TABLE` 后重启应用，`GET /sys/user` 仍 200（读不受影响）、
`POST /sys/user` 返回 `权限规则不可用，请联系管理员`（写 fail-closed）；补跑 `make migrate-rules`
后恢复正常。

## 6. 单测（不依赖数据库）

`app/core/routers/perm_test.go` 分两层：

1. `TestMatchRule`：14 条，覆盖方法不符、段数不同、尾斜杠、逗号批量删、自助接口不拦；
2. `TestSeedRulesCoverTheMatrix`：**直接读迁移脚本**与 dump，解析出 75 条规则，逐条验证 17 个
   关键路径真的被守住，并检查每个 `apiid` 在 dump 的 `sys_api` 里存在。

第 2 层是这次特意加的：迁移脚本少一行 = 门少守一条路由，而没有任何测试会红。它当场抓到一个
错误期望（`PUT /sys/group/g1` 不是注册路由，真实路由是 `PUT /sys/group`）。

## 判不了（不冒充通过）

- **运行期改规则的生效时延**：缓存 30 秒，实测没等满一个周期就重启了。`reloadRules()` 提供了
  立即刷新的入口，但「线上改一条规则 30 秒内生效」这句话本轮只有代码依据，没有计时实测。
- **47 条不拦的路由**（`/monitor/*`、`/tool/*`、`/pub/*` 等）：本轮只保证「与旧行为一致」，
  它们该不该被保护是另一个决定，不在 T-47 范围。矩阵里 `/tool/gen` 两个账号都成功，就是这个现状。
- **`sys_api_rule` 的运维界面**：只能改库，没有管理页面。要不要做是产品决定。

## commit

- `d811b3d` 权限规则搬到数据侧：新增 sys_api_rule 与迁移脚本
