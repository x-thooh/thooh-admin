# 门记录 20261204T163057Z — platform 剩 6 条 WARN 收口（T-53）

批次：只做一类事——**把后端契约线的三条断言清到 0 并升档**：`gin.Context` 出持久化层、
回删补偿换事务。STL006 按使用者裁决留给 T-9（见第 5 节）。

## 改前基准（原样摘录）

主树 `make check-all`，2026-12-04（T-52 收尾后，commit `d66faa7`）：

```text
0 ERROR, 18 WARN  (scopes: entry, git, commit, cmd, workflow, hooks, budget, cicd,
modules, platform, secret, stale, state, worktree, build, baseline; mode: normal)
```

platform 域 6 条：`LAY001` 4（monitor/server.go、monitor/sysLogininfor.go、monitor/sysOperLog.go、
tools/excelize.go）、`TXN001` 1（system/sysUser.go 的 `SaveUser`）、`STL006` 1（`/profile` 挂载点）。

## 改后

命令：`make check-all`（树内）　退出码：0　证据：`deliverables/evidence/verify-20261204T163057Z.txt`

```text
0 ERROR, 9 WARN  (… 同域清单 …)
```

platform 域从 6 条降到 1 条，剩下的就是 STL006（第 5 节）。`LAY002` 8 条是 `accepted.json` 里的
存量，逐条盖章、本轮未动，门禁显示为「基线内」。

## 1. LAY001：`gin.Context` 出持久化层（4 → 0）

不是「换个 import」——每个函数原来都在用 `*gin.Context` 身上的东西。改法是把**要用的值**
摘成参数，让框架对象留在 api 层：

| 位置 | 原来从 context 拿 | 现在收什么 |
| --- | --- | --- |
| `monitor.GetServerInfo` | `Request`（算 ip） | `ip string` |
| `monitor.LoginInfoAdd` | `ClientIP()`、`User-Agent` | `ClientMeta{Ip, UserAgent}` |
| `monitor.SysOperLog.OperationLogAdd` | `Get("userId")`、`Request.Method`、`URL.Path`、ip | `RequestMeta{UserId, Ip, Method, Path}` |
| `tools.lzExcelExport.ExportToWeb` / `ExportExcelByStruct` | `Header()`、`Writer` | `http.ResponseWriter` |

调用侧的代价（如实记）：`clientMeta()` 与 `userIdOf()` 两个小助手落在 api / middleware 层，
11 处 `LoginInfoAdd` 与 11 处 `ExportToWeb` 的实参跟着改。这是分层的真实成本——值必须有人
在边界上摘下来，摘的地方就在 api 层。

## 2. TXN001：回删补偿换事务（1 → 0）

`SaveUser` 原来是「先提交用户行，再用 `defer`+`recover` 把角色/岗位失败时的四张表回删掉」。
两个问题：回删本身也会失败（库挂了照样删不掉），而且「先提交再回删」的窗口里别的事务读得到
那行半成品。

改成 `mysql.MysqlDb().Transaction(func(tx *gorm.DB) error {…})`：用户行、`sys_actor`、角色关联、
岗位关联要么全成要么全不成。为此把 `AddRolesByUser` / `AddPostByUser` 的写逻辑拆出 tx 版本
（`addRolesByUser(tx, …)` / `addPostsByUser(tx, …)`，错误靠返回值传，不 panic）；原来导出的
无 tx 版本保留，其它调用点（`SelectRoleAll`、`InsertRolesByUser` 的 api 调用）行为不变。

## 3. 断言升档（不清档就等于留绿灯）

| 断言 | 改前 | 改后 | 为什么 |
| --- | --- | --- | --- |
| `LAY001` | WARN | **ERROR** | 清到 0 还留在 WARN，下一次 gin 进 model 没人拦 |
| `TXN001` | WARN | **ERROR** | 同上；而且回删补偿是「看着像修好了」的典型 |

反向样本跟着补，**档位本身也要被样本卡住**（`LAY001e` / `TXN001e`：改回 WARN 就让 selftest 红），
外加 `TXN001t` 一条正对照（事务写法不报）——只造违规样本的话，判不出这条断言是不是在乱报。

## 4. 矩阵与文档同步

`universal-platform.md` 的 A2（import gin 4 → 0）、A4（`Transaction(` 0 → 1）、B4（STL006 为什么
仍判 WARN）、复核命令的期望值一起改；`HOOK008`（矩阵写的严重度必须与实现一致）与 `PLT002`
（复核命令的数字必须与实跑一致）当场各拦了一次——这两条断言这次都真的起了作用。

## 5. STL006 留给 T-9（使用者裁决）

`r.Static("/profile", "./static/images")` 的目标目录不存在。这不是「忘记建目录」：目录去留
取决于上传落本地磁盘还是对象存储，而那正是 T-9 的待决问题。使用者的裁决是**先跳过，跟 T-9
一起决定**，所以：

- STL006 保持 WARN，不升 ERROR（升档等于替使用者做决定）；
- T-53 因此是 5/6 而不是 6/6——**这一条不算修好**，门记录与看板都这么写。

## 判不了（不冒充通过）

- `SaveUser` 的事务只在真库上才验得了「失败真的回滚」。本轮没起容器，所以只验到「编译通过 +
  `go test ./...` 全绿 + 门禁 0 ERROR」。真机验证（带 roleIds 新建 → 故意让岗位写失败 → 查
  `sys_user` 无残留）留给 T-46 那一轮一起做，因为那轮本来就要起容器。
- `LAY002` 8 条存量（`auth`/`pub` 反向依赖别的模块本体）：盖章在 `accepted.json`，复查日期
  2026-12-31，本轮没动。

## commit

- `30dde7e` 清掉 LAY001 与 TXN001：gin 出 model 层，回删补偿换事务
