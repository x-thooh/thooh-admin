# SaaS 落地详细计划（执行级）

> 状态：**rollout v1 · 2026-12-07**。分工：`saas-platform.md` 说「要什么、怎么判」，
> 本文件说「先改哪个文件、怎么验、怎么退」。两份文件冲突时以设计文档的判据为准，
> 本文件的步骤随之调整——不许反过来改判据迁就步骤。
>
> 阅读顺序：§1 三条裁决 → §2 顺序 → §3–§6（P1 四段，可直接开工）→ §7（P2–P7 概要）。
> 看板任务号与 `tasks/board.json` 一一对应，本文件不另立任务号。
> 每段的具体改动点、验收命令与回滚路径都写在本文件，设计判据不在这里重复。

## 1. 三条裁决（2026-12-07 使用者定，不再是待定）

| # | 问题 | 裁决 | 选它的代价（必预写在这里，不写在验收后） |
| --- | --- | --- | --- |
| A | 定时任务的租户身份（`saas-platform.md` C5） | **系统租户 `tenant_id=0`** | 每个 job 都是越权面：漏登记一次就是全租户可见。所以配 `TEN008` 兜：job 下的 DB 访问必须显式走 `tenant.System()` 并在 `tenant-bypass.json` 逐条登记 |
| B | 租户进不进 JWT | **进 claims** | 换租户必须重新登录；老 token（无 `tenant_id` claim）在灰度期内一律 401，不兼容 |
| C | 平台运营身份 | **特殊身份，与租户内超管分开** | 多一张表 `ctl_platform_user` 与一条独立登录路径；`IsAdmin` 的语义要拆成两个函数 |

### A. 系统租户（`tenant_id=0`）

- `ctl_tenant` 里固定一行 `id=0, code=system`，**不可删、不可登录、不可建用户**。
- 定时任务以 `tenant.System()` 身份跑。`Resolver.For` 对系统租户返回**主库不加租户条件**的句柄
  ——这等价于 `WithoutScope()`，所以每一处越权都必须可枚举。
- `TEN008`（新）：`pkg/scheduler/` 下的 DB 访问必须显式走 `tenant.System()`，且每个 job 名在
  `tenant-bypass.json` 有一条记录（job 名 + 为什么必须跳租户）。扫描面是 `pkg/scheduler/`
  而不是 `app/core/utils/job/`——后者六个函数全是空壳，见 §12。
- 本裁决的具体落法：`mon_job` **不加** `tenant_id`（任务定义是平台资产，不是租户资产）；
  但 `mon_job_log` 要加 `tenant_id`，因为一条日志一定属于某次租户内执行。

### B. 租户进 JWT

- `CreateToken`（`app/core/utils/jwt/jwt.go:14`）加第 5 个参数 `tenantId`，claims 多一条 `tenant_id`。
  调用点只有 `modules/auth/api.go` 一处。
- `Gate`（`gate.go:95`）读 `claims["tenant_id"]`，与 `tenant.Resolve` 的结果比对，
  **不等则 401**（不是 403：跨租户 token 等于无效凭证，不能提示「你属于别的租户」）。
- 缺 `tenant_id` 的老 token → 401，不兼容。理由：灰度期本来就短，登录重来一次的成本远低于
  「缺字段时猜一个默认租户」。
- 并入 `TEN006` 的判据：三来源优先级被单测钉住，**且** token 租户与解析租户不一致必须拒。

### C. 平台运营身份（特殊身份）

- 新表 `ctl_platform_user`（`id`、`username`、`password`、`status`、`crtim`），**在控制面，不在数据面**。
- 登录入口独立：`/platform/login`，只查 `ctl_platform_user`，不进 `sys_user`。
- `IsAdmin`（`sysUser.go:115`，现在判 `UserId == "u1"`）拆成两个：
  - `IsTenantOwner(userID)`：租户内超管，替代 `sysRoles.go:101` 现有的 `IsAdmin` 调用；
  - `IsPlatformOperator(userID)`：读 `ctl_platform_user`，走 `WithoutScope()` 并登记越权点。
- `TEN010`（新）：代码里不得出现 `== "u1"` 这类硬编码身份判断。
- 本裁决单独开树 `T-68`：它改登录路径与身份语义，与「租户隔离」是两类改动。

这三条都已写进 `T-56` / `T-68` 的 detail，不再挂在看板上当待定项。

## 2. 执行顺序（每一步都能单独合）

| 步 | 任务 | 树名 | 可合条件 | 依赖 |
| --- | --- | --- | --- | --- |
| 1 | `T-65` P1b 登录 + 缓存键 | `task/T-65` | 同用户名两租户各自登录且互不可见；`make check` 0 ERROR | 无 |
| 2 | `T-64` P1a ctx 贯穿 | `task/T-64` | `TEN002` 以 WARN 上线并测零 | 无（与 1 并行改不同文件，但都动 `auth`，串行更省事） |
| 3 | `T-66` P1d 索引基线 | `task/T-66` | 登记表都有 `(tenant_id,…)` 索引；EXPLAIN 无全表扫 | 建议在 `T-56` 加列之后跑，否则索引建在没列的表上 |
| 4 | `T-56` P1c 控制面 + `row` | `task/T-56` | 两租户各建用户 A 读不到 B；`TEN001`–`TEN006` 升 ERROR | 1、2、3 |
| 4b | `T-68` 平台运营身份（裁决 C） | `task/T-68` | `ctl_platform_user` 可登录；`IsAdmin` 拆成两个函数；`TEN010` 通过 | 4 |
| 5 | `T-57` P2 `schema`/`db` | `task/T-57` | 同实例三种租户各 CRUD 一遍 | 4 |
| 6 | `T-58` P3 插件基座 | `task/T-58` | 20 个模块全走注册表；`PLG001`/`PLG003` | 4 |
| 7 | `T-59`/`T-60`/`T-61` P4/P5/P6 | 各自 | 见 §7 | 6 |
| 8 | `T-62` P7 配额与计量 | `task/T-62` | 限额有读取方；用量表只追加 | 5 |

`T-63`（`platform` 域拆域）随时可插，不依赖任何 SaaS 任务；它挡住的是「新 `not_applicable`
格子进不了「判不了」聚合」，与功能无关。

## 3. P1b / `T-65`：登录与缓存键的租户化（先做这一段）

### 3.1 改动面（每一处都要动，漏一处就是串号）

| 文件 | 函数 / 位置 | 现在 | 改成 |
| --- | --- | --- | --- |
| `modules/auth/service.go` | `findUser`（`:27`） | `Where("username = ? AND avtag = 1", username)` | `Where("tenant_id = ? AND username = ? AND avtag = 1", tid, username)` |
| `modules/auth/service.go` | `findUserById`（`:34`） | `First(&u, "id = ? AND avtag = 1", id)` | 加 `tenant_id`（刷新 token 的路径，漏了就能跨租户刷新） |
| `app/admin/model/system/sysUser.go` | `IsExistUser`（`:127`） | `Where("username = ?", loginName)` | 加 `tenant_id` |
| `app/admin/model/system/sysUser.go` | `IsExistUserByPhoneNumber`、`IsExistUserByEmail` | `Where("monum = ?")` / `Where("email = ?")` | 加 `tenant_id`——手机号与邮箱同样会跨租户撞 |
| `app/admin/model/system/sysUser.go` | `FindUserByName`（`:155`） | `Where("username = ?")` | 加 `tenant_id` |
| `app/admin/model/cache/pwdErrCntCache.go` | `Get/Set/DeletePasswordTryCount` | 键 = `PwdErrCntCacheKey + username` | 键 = `PwdErrCntCacheKey + tid + ":" + username` |
| `app/admin/api/system/user.go` | `:85`、`:94`、`:102` | 传 `param.UserName` | 传 `tid` + `UserName` |
| `modules/auth/api.go` | `:46`、`:53`、`:58` | 传 `bo.UserName` | 传 `tid` + `UserName` |

`tid` 从哪来：本段还没做中间件（`T-56` 才做），所以先引入一个最小的
`pkg/tenant`：`FromRequest(c *gin.Context) string`，解析顺序 **header `X-Tenant` → host 子域 →
默认租户**。默认租户让这一段可以在没有控制面的前提下先合、先测。

### 3.2 分两次提交（回滚粒度不同）

1. **登录 SQL 的租户化**（`service.go` 2 处 + `sysUser.go` 4 处 + `auth/api.go` 的 `findUser` 调用）。
   回滚 = 还原 SQL，不涉及缓存。
2. **缓存键的租户化**（`pwdErrCntCache.go` 3 个函数 + 6 个调用点）。
   回滚 = 还原键格式；旧键会自然过期，不需要清库。

顺序不能倒：先改缓存键再改 SQL，会出现「按租户隔离了计数、但登录仍查全局」的中间态——
测试看到的现象与缺陷不一致，排查会被带偏。

### 3.3 验收（可粘贴）

```bash
make check-all                                  # 期望 0 ERROR
grep -rn 'Where("username = ?' --include=*.go app modules | wc -l   # 期望 0
go test ./... -run 'TestLoginTenant' -race      # 新增单测：两租户同名用户
```

单测要求：同一张表里插两个 `admin`（`tenant_id` 不同），各自用正确密码登录，断言拿到的
`user_id` 不同、且各自 token 的 `tenant_id` 是自己那个。这条测试就是 `T-65` 的停机条件。

### 3.4 回滚路径

代码部分 `git revert` 即可；DDL 部分走 `make migrate-sql NAME=tenant_user DIR=down`。

**改判据留痕（2026-12-08，T-65 落地时发现原文写错了）**：原文写「本段不引入 `tenant_id` 列，
靠『列不存在时 tid 恒为默认值』兼容」——这句自相矛盾。SQL 里写了 `WHERE tenant_id = ?`，
列不存在时查询直接报错，没有「恒为默认值」这回事。所以 `T-65` 必须自带列：
`20261208_tenant_user.up.sql` 给 `sys_user` 加 `tenant_id`，down 是 `DROP COLUMN`。
其余 41 张表仍由 `T-56` 批量处理。

### 3.5 落地后的三处修正（实测，不是推演）

| # | 原计划 | 实际 | 为什么 |
| --- | --- | --- | --- |
| 1 | `tenant_id BIGINT NOT NULL DEFAULT 0` | `VARCHAR(32) NOT NULL DEFAULT 'default'` | 数字 0 与「系统租户」撞车（D-40 里 0 是 system，不可登录）；而存量用户必须落在能登录的那一档。字符串码同时让 SQL 与日志可读，不用 join 才能知道是哪个租户 |
| 2 | 改动面 8 行（6 个函数 + 3 个缓存函数） | **11 个调用点**要一起改签名 | 计划列的是「函数/位置」，没数调用方。`IsExistUser` 3 处、`IsExistUserByPhoneNumber` 2 处、`IsExistUserByEmail` 2 处、`FindUserByName` 2 处、`findUser`/`findUserById` 各 1 处 |
| 3 | 「单测 -race」即可 | 测试判**源码文本**，不连库 | 仓库没有 sqlite / sqlmock，CI 也没有 MySQL；缺陷形态是「某处 SQL 忘了 tenant_id」，文本判得了，改回去立刻红。先例：`app/core/routers/perm_test.go` 直接读迁移脚本判权限映射 |

### 3.6 `make check-all` 不跑 `go test`

```text
check:      verify.py --root <root>          # 不含 go test
check-all:  verify.py --root <root> --all    # build 慢域只跑 go build / go vet / gofmt
test:       go test ./...
```

所以「有测试」不等于「被门禁守着」。本任务的证据必须同时给出 `make check-all` 与 `make test`
两条退出码；只看 `make check` 会漏掉测试失败。**这条对后面 11 条任务同样成立。**

## 4. P1a / `T-64`：ctx 贯穿

### 4.1 三步走（每步一次提交）

| 步 | 范围 | 改法 | 判据 |
| --- | --- | --- | --- |
| 1 | `api.go` 17 个文件 | 已经能拿到 `c`，把 `c.Request.Context()` 往下传 | 编译通过 + 现有测试绿 |
| 2 | `service.go` 2 个文件 | 签名加 `ctx context.Context` 首参 | 同上 |
| 3 | `app/admin/model/**` 约 20 个文件 | 同上，逐个改 | `TEN002` 的 WARN 数下降 |

**为什么传 `context.Context` 而不是 `*gin.Context`**：矩阵 A2 要求「`gin.Context` 不出 api 层」，
model 层 import gin 现在被判 ERROR。传 `*gin.Context` 会把已经清到 0 的 `LAY001` 重新点着。

### 4.2 resolver 的形状（本段只立接口，不接实现）

```go
// pkg/tenant：所有业务 DB 访问的唯一入口
type Resolver interface {
    For(ctx context.Context) (*gorm.DB, error)
}

// ctx 里没有租户 → 返回错误，不返回主库句柄。
var ErrNoTenant = errors.New("tenant: 上下文里没有租户")
```

本段交付的是「调用点能拿到 ctx」这一件事，`For` 的实现留 `T-56`。所以 `TEN002`
（不得直调 `mysql.MysqlDb()`）在这一段只能以 **WARN** 上线测零——判 ERROR 会让
「还没接 resolver」的中间态永远红。这是刻意的，写在 `T-56` 的升档条件里。

### 4.3 风险

- 签名改动会波及 `tests/` 里的现有测试；每改一层跑一次 `make check-all`，别攒到最后。
- `app/admin/model/system/sysUser.go:153` 的 `FindUserByName` 现在 `panic(R.FailResult(err))`，
  改签名时顺手改成返回 error——panic 在 gin.Recovery 下会变成 500，登录失败看起来像服务器崩了。

## 5. P1d / `T-66`：索引基线

### 5.1 先量再建（不许无脑每表加一列）

| 查询形状 | 出现在哪 | 索引 |
| --- | --- | --- |
| 按租户 + 用户名 | `sysUser.go:127/155`、`auth/service.go:27` | `(tenant_id, username)` |
| 按租户 + 主键 | 各模块 `First(&x, "id = ?")` | `(tenant_id, id)` |
| 按租户 + 时间倒序分页 | 各列表接口的 `crtim` 排序 | `(tenant_id, crtim)` |
| 按租户 + 手机/邮箱 | `IsExistUserByPhoneNumber`/`ByEmail` | `(tenant_id, monum)`、`(tenant_id, email)` |

### 5.2 DDL 走手写 up/down（照现有形状）

`cmd/migrate/sql/` 下已有 `20261204_sys_api_rule.up.sql` / `.down.sql`，`runSQLMigration`
+ `splitStatements` 已能跑。新增 `20261210_tenant_index.up.sql` / `.down.sql`，
Makefile 加 `migrate-tenant-index` / `migrate-tenant-index-down` 两个目标（命令表同步更新）。

`down` 必须真的能回：`DROP INDEX` 逐条写，不写「注释掉 up 的语句」。

### 5.3 验收

```bash
grep -cE "^\s+(UNIQUE )?KEY " thooh-go.sql          # 建完后应显著大于 2
EXPLAIN SELECT * FROM sys_user WHERE tenant_id=1 AND username='admin';   # 期望走索引，不是 ALL
```

`EXPLAIN` 那一条是人工核对，不是门禁断言——所以本任务在 `saas-platform.md` 里
没有 registry 断言，属于「靠停机条件验收」的一类（见 §7 的表注）。

## 6. P1c / `T-56`：控制面 + `row` 策略

### 6.1 控制面三张表（先建表，再写代码）

| 表 | 关键列 | 说明 |
| --- | --- | --- |
| `ctl_tenant` | `id`、`code`、`name`、`isolation`（`row`/`schema`/`db`）、`status`、`dsn`、`expire_at`、`crtim` | `isolation` 是租户级字段，不是全局配置；`id=0` 是系统租户（裁决 A） |
| `ctl_plan` | `id`、`code`、`name`、`limits_json` | 配额定义，`T-62` 消费 |
| `ctl_tenant_plugin` | `tenant_id`、`plugin_name`、`enabled` | `PLG003` 判它每行指向已注册 manifest |
| `ctl_platform_user` | `id`、`username`、`password`、`status`、`crtim` | 裁决 C：平台运营身份与租户内超管分开，登录走 `/platform/login` |

数据面两张表随本段一起动（裁决 A）：`mon_job` **不加** `tenant_id`（任务定义是平台资产）；
`mon_job_log` 加 `tenant_id`（一条日志一定属于某次租户内执行）。

### 6.2 中间件插入点（顺序不能错）

```text
logs.Logger → gin.Recovery → error2.Recover → utils.Core
  → tenant.Resolve   ← 新：header X-Tenant → host 子域 → 默认租户
  → jwt.Gate         ← 读 token，校验 token.tenant_id == 已解析租户
  → permGate
```

`tenant.Resolve` 必须在 `jwt.Gate` **之前**：`/login` 在 `gate.go:18` 的 `publicExact` 里，
登录请求也要有租户可查（否则 §3 改的 SQL 没有 `tid` 可用）。

### 6.3 42 张表的 expand-contract（三阶段，每阶段一次迁移）

| 阶段 | 做什么 | 可回滚？ | 观测 |
| --- | --- | --- | --- |
| 1 | 加 `tenant_id BIGINT NOT NULL DEFAULT 0`（默认值让存量行落在默认租户） | 可：`DROP COLUMN` | 无 |
| 2 | 双写：写入时显式给 `tenant_id`；读取仍兼容默认值 | 可：去掉写入 | 比对 `tenant_id=0` 的行数是否停止增长 |
| 3 | 收紧：去掉默认值、加 `(tenant_id, …)` 索引、开启 `TEN001`/`TEN002` ERROR | **不可逆**（丢默认值语义） | 先备份，再灰度 |

阶段 3 之前必须有备份，且 `cmd/migrate` 要打印这次动了哪些表（现有机制会打印）。

### 6.4 验收

```bash
make check-all                                   # 0 ERROR，TEN001–TEN006 已升 ERROR
# 两个租户各建一个用户，A 读不到 B：
curl -H 'X-Tenant: a' -H "Authorization: $TA" '.../sys/user/list' | grep -c '"userName":"b-only"'
# 期望 0
```

## 7. P2–P7 概要（每段：改动面 / 验收 / 回滚）

| 段 | 改动面 | 验收 | 回滚 |
| --- | --- | --- | --- |
| P2 `T-57` | `pkg/tenant` 加 `schema`/`db` 两实现；每租户一个 `*gorm.DB`；`make migrate-tenant` 循环 | 同实例三种租户各 CRUD 一遍；迁移幂等 | 策略字段回落 `row`，多余的池关掉 |
| P3 `T-58` | 20 个 `modules/*/plugin.go`；`app/admin/router.go` 改遍历注册表；`module_new.py` 写注册 | `PLG001`/`PLG003`；`grep -c 'xxx.Init(e)'` 归零 | 注册表退回手写 import（保留两套一天） |
| P4 `T-59` | `tool_form` → 路由生成器；生成路由必须过 `permGate` | 一个资源不改代码可增删改查 | 关掉生成开关，路由消失 |
| P5 `T-60` | 进程插件契约：`TENANT_ID`/`DB_DSN`/`PORT` 下发 + 健康检查 + 重启上限 | 一个仓外插件可启停，进程可观测 | 停进程即可，无数据变更 |
| P6 `T-61` | `GET /api/ui/schema`；Redis 缓存 + 按 resource 失效；`tests/ui-schema/*.json` | `UIS001` 通过 | 接口下线，前端回退硬编码 |
| P7 `T-62` | `ctl_plan.limits_json` 读取方；用量事件表（只追加） | 超限行为可复现 | 关掉限额检查 |

注：`T-57`/`T-59`/`T-60`/`T-65`/`T-66` 五段**没有 registry 断言**，验收靠上表的
「停机条件」。这是已知缺口，不是遗漏——它们该有的机器判据是集成/契约测试，落在 `tests/`，
不需要新 scope。

## 8. 每个任务的操作规程（五段循环的落地动作）

```bash
git status                       # 干净
make task-new TASK=T-65          # 开树，看板自动写 doing + worktree
cd ../thooh-admin-wt/T-65
# …改代码，每改一类跑一次 make check…
make evidence                    # 结论必须带证据
git commit -F -                     # 一次提交说一件事
make task-done TASK=T-65         # 干净 + 看板 done + 已合并，三条都过才撤树
```

## 9. 不可逆操作与回滚（逐条写）

| 操作 | 可逆？ | 回滚路径 | 触发条件 |
| --- | --- | --- | --- |
| 加 `tenant_id` 列 | 是 | `DROP COLUMN`（阶段 3 之前） | — |
| 阶段 3 收紧（去默认值 + 索引） | **否** | 只能从备份恢复；`down` 脚本删索引但找不回被拒写的行 | 先备份 + 灰度一天 |
| 登录 SQL 加租户条件 | 是 | `git revert` | 登录失败率上升 |
| 缓存键加租户前缀 | 是 | `git revert`；旧键自然过期 | 计数不生效 |
| `sys_api_rule` 迁移 | 是 | `make migrate-rules-down` | — |
| 插件注册表切换 | 是 | 退回手写 import（两套并行一天） | 有模块路由 404 |

## 10. 深挖新增的三条缺陷（均已有裁决，不再悬空）

| # | 缺陷 | 证据 | 归到 |
| --- | --- | --- | --- |
| 1 | JWT 没有租户声明 | `app/core/utils/jwt/jwt.go:14` 的 `CreateToken` 只写 `user_name/user_id/dept_id/exp/iss/uuid` | **已裁**：进 claims（§1 B），落 `T-56` |
| 2 | 平台身份硬编码 `u1` | `sysUser.go:115` 的 `IsAdmin` 判 `UserId == "u1"`，`sysRoles.go:101` 用它决定「看全部角色」 | **已裁**：特殊身份（§1 C），落 `T-68` |
| 3 | 登录路径用 `panic` 报错 | `sysUser.go:153` 的 `FindUserByName` → `panic(R.FailResult(err))`，被 `gin.Recovery` 吞成 500 | `T-64`（改签名时顺手） |

## 11. 本文件数字的出处

```bash
grep -rn 'Where("username = ?' --include=*.go app modules | wc -l        # 3    §3.1
grep -rn "PasswordTryCount" --include=*.go app modules | wc -l           # 12   含 3 处定义与 3 条注释，调用点 6
grep -rn "IsAdmin(" --include=*.go app modules | wc -l                   # 2    定义 + 1 处使用
grep -rn "func CreateToken" -A 8 --include=*.go app | wc -l              # 9    §10-1
grep -cE "^\s+(UNIQUE )?KEY " thooh-go.sql                               # 2    §5.3
grep -rn "WithContext" --include=*.go app modules common pkg | wc -l     # 0    §4.1
```

## 12. 定时任务子系统现状（裁决 A 的真实落点，2026-12-07 复核）

裁决 A 只说「走系统租户」，没说改哪个文件。逐行读完之后，落点与原来写的不是一处：

| 事实 | 证据 | 影响 |
| --- | --- | --- |
| 真实执行器是 `pkg/scheduler/cron.go` 的 `RunSqlCron`，不是 xxl-job | `main.go:41` 调 `scheduler.InitCron()`；`cron.go:47` 读 `mon_job` | 裁决 A 的落点是 `RunSqlCron` + 那张 handler map |
| handler 注册表是一个 3 条硬编码 map | `cron.go:34-38`：`m["ryTask.ryNoParams"]`、`ryParams`、`ryMultipleParams` | `mon_job.code` 里的真实任务名几乎必然不在 map 里 |
| 调用失败被丢弃 | `cron.go:23` 的 `utils.Call(m, invokeTarget)` 返回值没人接；`invokeTarget.go:11` 在 key 不存在时返回 error | 任务「跑过」但什么都没做，日志里也看不到 |
| 并发设置是假的 | `mon_job` 的 `Concurrent` 是 `gorm:"-"`（`sysJob.go:32`，dump 无此列）→ 恒 0 → `cron.go:62` 的 `if concurrent == 0` 恒真 | 并发策略无效，等价于「全部按 policy 跑」 |
| 没有 panic 隔离 | `cron.go:21-25` 的 cron 回调没有 recover；`task.go:463` 有 recover，但那套 `ServiceTask` 没有调用方 | 一个 handler panic = 整个进程退出 = 全租户不可用 |
| 任务变更不热生效 | `RunSqlCron` 只在启动时读一次 `mon_job` | 开户时插入的任务要重启才生效 |
| xxl-job 那条线是死的 | `app/core/utils/job/job.go` 六个函数全是空壳且无调用方；`xxljob.go:31-33` 注册的是库自带的 example handler | 不要往这条线投工作 |

### 对计划的三个修正

1. **裁决 A 的落点改写**：`pkg/scheduler/cron.go` 的 `RunSqlCron` 与 `m` map，不是 `app/core/utils/job/`。
   `TEN008` 的扫描面因此是 `pkg/scheduler/`（不是 `app/core/utils/job/`）。
2. **job handler 注册表就是插件注册表**：`utils.Call(m, invokeTarget)` 的 map 与 `plugin.Manifest`
   是同一件事——都是「按名字找一段可执行代码」。所以 `T-58` 的注册表必须同时承载 job handler，
   否则会写出两套注册机制（插件一套、任务一套），将来必然对不齐。
3. **多租户放大了一个现存缺陷**：没有 panic 隔离 + 调用失败被丢弃，在单租户下是「任务静默失败」，
   在多租户下是「一个租户的 handler panic 崩掉所有租户」。这一条**不依赖 SaaS**，可以先单独修。

### 先修的收益（与 SaaS 无关，可独立合）

| 缺陷 | 修法 | 验收 |
| --- | --- | --- |
| cron 回调无 recover | 包一层 `defer recover`，记 job 名 + 租户 + 堆栈 | 故意 panic 的 handler 不让进程退出 |
| `utils.Call` 的 error 被丢 | 接住返回值，失败写 `mon_job_log` | 不存在的 invokeTarget 在日志里可见 |
| 并发设置是假的 | `mon_job` 加 `concurrent` 列，或删掉这个字段与相关分支 | 二选一，不许留着假字段 |

这三条登记为 `T-69`（不依赖任何 SaaS 任务）。

## 13. 开户（provisioning）与「哪些表不加 tenant_id」

`TEN001` 的判据是「`TENANT_TABLES` 登记表内的 model 必须有 `TenantID`」。这张登记表本身没定义，
而它决定了 42 张表里哪 35 张要加列、哪 7 张不加。先把这个分叉说清，否则 `T-56` 的第一步就走不下去。

### 13.1 三类表

| 类 | 判据 | 表 | 加 `tenant_id`？ |
| --- | --- | --- | --- |
| 平台资产 | 随**代码版本**变，不随租户变 | `sys_api`（73 行）、`sys_api_rule`（75 行）、`mon_job`、`sys_menu`（19 行） | 不加 |
| 租户数据 | 每个租户一份，语义上属于某租户 | 其余约 37 张（`sys_user`/`sys_role`/`sys_org`/`sys_post`/`sys_actor`/`sys_role_*`/`mon_*_log`/`demo_*`/`tool_form`/`tool_num`/`tool_dict`/`tool_dict_data`/`sys_oss`…） | 加 |

`sys_api` 与 `sys_api_rule` 必须是平台资产的**理由**：它们是「代码的权限声明」——一个路由存在与否
取决于代码，不取决于租户。每租户一份的后果是：插件新增一条路由，要往 N 个租户各插一行，
漏一个租户就是「该租户访问该接口被拒」。而 `sys_role_api`（76 行）是租户数据：哪个角色有哪个权限，
本来就是各租户自己配的。这一刀切在「声明」与「授权」之间，位置是清楚的。

### 13.2 `sys_menu` 定为平台资产（2026-12-07 裁决）

**裁决：① 平台资产，不加 `tenant_id`。** 菜单定义留在 `sys_menu`，租户不能隐藏/改名菜单；
「按套餐开放功能」靠 `permGate`（`sys_api_rule` 本来就是平台级），不靠菜单表。

- 代价（预写）：租户看不到「按自己的套餐隐藏入口」这种能力；要隐藏只能在 `sys_role_menu`
  这一层做（那是租户数据，已有）。菜单改名需求出现时，要改成 §13.2 的 ③ 两层模型。
- 被否：② 加列 + 开户复制 19 行——复制要做 id 重映射（`pid` 父子 + `sys_role_menu` 引用），
  加一条菜单要同步 N 个租户；③ 两层（`ctl_menu` + `tenant_menu`）——干净，但现有 19 条菜单的
  读取方三处（`modules/sys/menu`、`pub`、`auth`）都要改，成本要等真实需求出现才付。
- 何时重开：出现「租户要自定义菜单名/图标/顺序」的真实需求时，改走 ③。

### 13.2b `tool_dict` / `tool_dict_data` 按语义推定为租户数据

**推定，未单独裁决**：业务字典（订单状态、行业分类）随租户变，所以加 `tenant_id`。
标注在这里而不是藏进清单，因为它是推定：若实际需要「全租户共享一套字典」，改成平台资产
只影响这 2 张表，回滚面很小。`T-56` 开工时若发现字典读取方（`modules/tool/dict/*`）改动面过大，
这一条要重新提出来裁决。

### 13.3 开户要 seed 什么（现在完全没有这段代码）

`grep -rln "开户\|provision\|seed\|InitTenant" --include=*.go app modules pkg cmd` 只命中
`app/core/routers/perm_test.go`（测试文件）——**没有任何开户实现**。一个空库租户的表现是：
登录成功、菜单为空、前端白屏。开户需要写的行数：

| 表 | dump 里的种子行数 | 新租户要不要 |
| --- | --- | --- |
| `sys_menu` | 19 | 按 §13.2 的裁决（①则不需要） |
| `sys_api` | 73 | 不要（平台资产） |
| `sys_api_rule` | 75 | 不要（平台资产，走 `make migrate-rules` 一份） |
| `sys_role` | 2 | 要（超管 + 普通） |
| `sys_role_menu` | 19 | 要（仅 §13.2 选 ②/③ 时） |
| `sys_role_api` | 76 | 要（超管全开） |
| `sys_org` | 16 | 要（至少 1 条根组织） |
| `sys_post` | 4 | 要（可空，但前端岗位下拉需要） |
| `sys_actor` | 31 | 要（与用户/角色/岗位关联，开户只建 1 条） |
| `sys_user` | 9 | 要（1 个租户超管） |
| `tool_dict` / `tool_dict_data` | 3 / 19 | 要（字典空 → 下拉全空） |
| `sys_config` | 3 | 要（验证码开关等） |

`sys_dict_type` 与 `sys_dict_data` 在 dump 里是 **0 行**（这两张表没人用），字典实际在
`tool_dict*`。开户清单按上表写，不按表名猜。

### 13.4 开户的三个硬要求

1. **幂等**：重复开户不产生重复角色/组织。用 `(tenant_id, code)` 做幂等键，不靠「先查再插」。
2. **事务**：13.3 的所有 INSERT 在一个事务里。半开完的租户比开不出来的更难查。
3. **可审计**：开户动作写 `mon_oper_log`（带 `tenant_id`），否则「谁开了这个租户」永远答不上来。

这一段登记进 `T-56`（开户是 P1c 的一部分，不是单独一段），但 §13.2 的裁决要在 `T-56` 开工前给。

### 4.4 落地后的实测（2026-12-08，T-64 完成）

| 计划写的 | 实测 | 差在哪 |
| --- | --- | --- |
| `api.go` 17 个文件 | 17 个，纯机械替换 | 与原估计一致 |
| `service.go` 2 个 | 4 个（`auth/service.go`、`app/admin/service/{tools,monitor}`） | 漏计了 `app/admin/service` 这个旧层 |
| `app/admin/model` 约 20 个文件 | **`app/admin/model` 15 个文件、127 个函数** | 原估计按「文件」算，实际按「函数」算才对：一个文件里十几个函数都要加 ctx |
| 「`TEN002` 以 WARN 上线测零」 | WARN → 逐批降到 0 → **升 ERROR**（`ad77d12`） | 符合计划 |

两处不是机械替换：

1. **定时任务**（`pkg/scheduler/cron.go`）跑在请求之外，身份是**系统租户**（D-40）。它读 `mon_job` 这个
   平台资产，本来就不该按租户限定——越权面收敛成一个可枚举的入口，配 `TEN008` 兜。
2. **权限门**（`perm.go`、`permGate`）读的 `sys_api_rule`/`sys_api`/`sys_menu` 同属平台资产，
   走 `tenant.Platform()` 而不是 `tenant.DB(ctx)`。具名入口能 `grep` 出来逐条审，裸句柄不行。

工具上的一个事实值得记下来：127 个函数的 ctx 贯穿是**编译器驱动**做出来的——反复
`go build` → 读 `not enough arguments in call to X` → 给 X 加 `ctx` 或给调用点补 `ctx, `
→ 再 build，收敛了 73 轮。人肉做同一件事的失败率远高于让编译器当检查表。

## 14. P1c 落地记录（T-56，2026-12-08）

| 计划写的 | 实际 | 差在哪 |
| --- | --- | --- |
| 「42 张表加 tenant_id」 | **23 张**（22 张有 model + `sys_user`），6 张平台资产不加 | D-42 把 `sys_menu`/`sys_api`/`sys_api_rule`/`mon_job`/`tool_code_*` 划成平台资产，清单落在 `.harness/specs/tenant-tables.json` |
| 「每张表一个 model」 | **34 个 struct** | 14 张表有两套 model（`app/admin/model` 与 `modules` 各一套），只加一套等于一条路径写进去、另一条读不到 |
| 「254 处调用点收敛」 | 已由 T-64 完成 | — |
| 「按租户限定的查询」 | GORM 四个回调 + **10 处手写 SQL** | 回调管不到 `Raw(...)`：它的 `FROM` 子句在字符串里，判断不出该不该加条件 |

### 三条不是机械替换的地方

1. **清空登录日志原来是一句 `truncate table mon_login_log`**：任何租户的管理员点一下，
   所有租户的登录日志一起消失。多租户下这不是「顺手」，是数据毁灭。改成按租户 `delete`。
2. **`ctl_tenant` 没有 `tenant_id` 列**：这张表就是「租户」这个维度本身，给它加租户列是循环定义。
   回调按「model 有没有 `tenant_id` 列」判断该不该加条件，所以它自动跳过——不需要白名单。
3. **定时任务的系统租户身份**（D-40）：`pkg/scheduler/cron.go` 用 `tenant.System` 建 ctx，
   并登记进 `tenant-bypass.json`。请求之外的越权面因此只剩一条，且可枚举。

### 验收（真库，非纸面）

`make check-all` 绿不等于隔离成立。验收跑在真 MySQL 上：两个租户各建一个同名用户，
互不可见；无租户的 ctx 必须报错。记录在
`.harness/deliverables/gates/20261207T184433Z-tenant-isolation.md`。

那次导入顺手抓到 L-31：dump 里 `sys_user.tenant_id` 少了两个空格缩进，
静态校验器按同一假设数漏了一列，两个校验器都说「对」，真库第一句就 `ERROR 1136`。
**校验器与被校验数据共用假设时，校验退化成了自我确认。**
