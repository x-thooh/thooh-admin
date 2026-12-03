# 门记录 20261203T131330Z — 高危写接口的服务端权限门（T-43 验收）

批次：只做一类事——**给 `/sys/*` 与 `/system/*` 的高危写接口加服务端权限校验**，
拦住「有 token 就能写」这个交付硬伤。代码两个文件（`app/core/routers/perm.go` 新增、
`routers.go` 挂一行），单测一个文件。

## 验收口径（看板 T-43 原文）

> 实测（2026-12-02，8081 上跑本工作树代码）：thooh 账号只有 3 条 bpmbus 权限、角色「普通用户」，
> 却能用 DELETE /sys/user/:ids 与 DELETE /system/user/:id 直接打穿。……本任务按方案 A 收口：
> 只保护高危写接口（/sys/* 与 /system/* 的 user/role/menu/config/api/dept/post/notice/dict），
> 权限映射在 Go 里显式声明。

## 实现要点

- `requiredPerm(method, path)`：路径前两段查 `guardResources` 表；DELETE→`:remove`、POST/PUT→`:edit`；
  `/system/user/resetPwd` 点名覆盖为 `system:user:password`；`/system/user/profile*` 是自助面，不拦。
  表外命名空间（`/monitor/*`、`/tool/*`、`/pub/*` 等）不拦——判不了的不冒充守住，漏的面在看板里。
- 权限来源复用 `system.GetMenuPermission`（T-40 后按 dump 口径查 `sys_role_actor→sys_role_api→sys_api.perm`），
  它自带 `IsAdmin("u1") → *:*:*` 的短路。**这不是本轮新增的特判**：dump 缺 9 条 `system:*:add`，
  按数据给权限 admin 会自锁（缺的 9 条登记 T-44，IsAdmin 的裁定在 T-39 ②）。
- 门挂在 `jwt.Gate()` 之后（要读它放进上下文的 userId），`routers.go` 里紧随其后一行。

## 先合主树再实测（这棵树从 11-14 的旧快照分出）

实现依赖 T-38（`sys_api.perm` 改成 `system:*` 长发前缀）与 T-40（`SysUser.UserId` 改 string）。
不先合并，门上要的 `system:user:remove` 与库里给的 `sys:user:delete` 对不上，测出来的全是没有权限。
`git merge main` 冲突只有 `board.json` 与 `INDEX.md`：board 取主树那份（T-43=鉴权门 doing 本就在主树），
INDEX 按合后的磁盘重算。合完 `make fmt/build/vet` 全 0，`go test ./app/core/routers/` ok。

## 现场

镜像源（docker.xuanyuan.me）对 `golang:1.26-alpine` 返回 403「免费节点当前繁忙」，拉不到基础镜像。
改走宿主交叉编译：`CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build`（宿主 go1.26.10），
套进已有的 `thooh:1.0.0` 运行时层（tzdata/证书都在），`thooh:t43` 起在 :8081。

数据库不走共享卷的 `thooh-go`：把当前 dump 导进独立 schema `thooh_perm_check`
（mysql exit 0、日志 0 ERROR、19 条菜单、`system:user:*` 五条口径齐），应用用 `THOOH_DB_NAME` 指过去。
拔掉权限门必踩的坑：测试期间 admin 的空体 POST 会真建出用户，脏的也只能是这份 scratch 库。

## 实测矩阵（base http://127.0.0.1:8081，密码 admin123）

| 账号（角色） | 请求 | 响应 |
| --- | --- | --- |
| zl/u6（普通用户，3 条 bpmbus） | `DELETE /sys/user/zzz` | `{"code":500,"msg":"没有权限执行该操作"}` |
| zl/u6 | `DELETE /system/user/zzz` | 同上，拦 |
| zl/u6 | `POST /sys/user {}` | 同上，拦 |
| zl/u6 | `PUT /system/user/resetPwd {}` | 同上，拦（点名覆盖生效） |
| zl/u6 | `GET /sys/user?pageNum=1` | `{"code":200,"msg":"成功",...,"total":9}` ——读接口不拦 |
| zl/u6 | `PUT /system/user/profile {}` | `{"code":500,"msg":"参数不能为空"}` ——自助面放行到 handler |
| zl/u6 | `DELETE /monitor/job/1` | `{"code":200,"msg":"操作成功"}` ——表外命名空间，按设计不拦（覆盖面见下） |
| thooh/u2（管理员角色） | `DELETE /sys/user/zzz` | `{"code":200,"msg":"成功","data":1}` ——角色授了 `system:user:remove`，过门 |
| admin/u1（IsAdmin 短路） | `DELETE /sys/user/zzz` | 同 u2，过门 |
| admin/u1 | `POST /sys/user {}` | `{"code":200,"msg":"成功","data":"877228787691589"}` ——过门（handler 的输入校验另记 T-46） |

单测：`TestRequiredPerm` 12 例（拦/不拦/覆盖/表外）、`TestHasPerm` 4 例（通配/具名/降级/空），全过。

## 工具链

```
make fmt        → 无输出
make build      → exit=0     make vet → exit=0
make check-all  → 0 ERROR, 43 WARN，exit=0（build 域含在内）
make evidence   → .harness/deliverables/evidence/verify-20261203T131330Z.txt
go test ./app/core/routers/ → ok
```

## 本轮没做到与故意没做

- **覆盖面只到 `/sys/*` 与 `/system/*`**：129 条变更类路由里 monitor/tool/pub 的写接口仍无服务端权限校验
  （实测 `DELETE /monitor/job/1` 以 u6 身份 200）。这是 T-43 原文就划定的方案 A 范围，不是遗漏；
  全覆盖要么靠数据（`sys_api` 加 path/method 列映射，牵动迁移与 dump，另记 T-47），要么继续扩表。
- 测试里看到的两笔 handler 级问题登记 **T-46**：空 JSON 体能建出用户（`POST /sys/user {}` 返回新 id）、
  `DELETE` 不存在的 id 返回成功（`data:1` 是「处理了 1 个 id」不是命中行数）。都是旧 handler 的输入校验缺口，
  不属本轮的「门」。
- 权限门读库口径依赖 T-40 的 string 主键与 T-38 的 `system:*` 改名——这两笔在旧分支上是缺的，
  先合 main 才测得出真实结果；这份记录里的数字都是合完 main 之后跑的。
