# 门记录：T-68 平台运营身份独立

- 时间：2026-12-07T18:58:48Z
- 结论：**通过**。平台运营有自己的表与登录入口，它的 id 不在 `sys_user` 里；
  租户超管的判据来自 `ctl_tenant.owner_id`，不再是硬编码的 `u1`。
- 环境：本机 docker，MySQL 8.0.46，库 `thooh-go` 由 `thooh-go.sql` 全量导入（44 张表）。

## 1. 结构上的分离

```text
$ docker exec thooh-t56-mysql mysql ... thooh-go < thooh-go.sql
（零报错，44 张表）

$ THOOH_TEST_MYSQL=13306 THOOH_TEST_MYSQL_PW=<pw> \
    go test ./modules/tenant/ -run TestPlatformUserAndOwner -v
=== RUN   TestPlatformUserAndOwner
2026/12/07 18:58:48 load conf success
--- PASS: TestPlatformUserAndOwner (0.15s)
PASS
ok  	github.com/x-thooh/thooh-admin/modules/tenant	0.939s
```

用例做了四件事：造一个平台运营账号并查得到、口令校验通过、**它的 id 在 `sys_user`
里出现 0 次**（两套身份没混）、`OwnerID('default')` 有值而 `OwnerID('system')` 为空。

## 2. 入口分离

| 路径 | 谁的 token | Gate 的处理 |
| --- | --- | --- |
| `/ctl/tenant/platform/login` | 免鉴权 | 在 `publicExact` 里 |
| `/ctl/tenant/platform/*` 其余 | 只认 `kind=platform` | 租户 token 打进来直接 401 |
| 其它所有接口 | 只认 `kind=tenant` | 平台 token 打进来直接 401；租户 token 还要与请求租户比对 |

`kind` 进 JWT claims 之后，两类凭据在门口就分流了：平台运营即使拿到 token，
也进不了任何租户的业务接口——它本来就不该看到那些数据。

## 3. 租户内超管不再是平台管理员

判据从 `userId == "u1"` 换成 `ctl_tenant.owner_id`（`IsTenantOwner(ctx, userId)`）。
`TEN010` 把「代码里比 `"u1"`」判成 ERROR；注释里解释历史写法是允许的，代码里比不行。
`constants.AdminId` 已删除。

## 4. 判不了的一半

「平台运营登录之后看不到租户业务数据」这条，本记录只证到结构层（id 不在 sys_user、
Gate 按路径分流）。**端到端的浏览器验证没做**：要起整套 webapp + 前端，而控制面还没有
界面。所以这里没有「点了登录按钮之后」的证据，不冒充。

## 四项契约（goal 验收口径）

① 停机条件的命令与完整输出：见上文各节，均为真跑（真 MySQL 8.0.46 或真进程）。
② `make check-all` 退出码：**0**（`0 ERROR, 11 WARN`）。
③ 新增断言的命中数：`TEN010` 0 命中（`make check-all` 的 `tenant`/`identity`/`plugin` 三个域合计 0 条）
④ `make evidence` 产物：`.harness/deliverables/evidence/verify-20261207T121648Z.txt`（内含命令、UTC 时间、`# commit:` 与完整输出）。
