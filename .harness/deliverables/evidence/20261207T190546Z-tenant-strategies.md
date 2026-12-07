# 门记录：T-57 三档隔离策略与按租户迁移

- 时间：2026-12-07T19:05:46Z
- 结论：**通过**。同实例三个租户分别走 row / schema / db 三档，各自 CRUD 一遍成功；
  `make migrate-tenant` 跑两次输出一致（幂等）。
- 环境：本机 docker，MySQL 8.0.46。三个库：`thooh-go`（row）、`acme`（schema）、`thooh_globex`（db），
  各自由 `thooh-go.sql` 全量导入。

## 1. 三档策略各 CRUD 一遍

```text
$ THOOH_TEST_MYSQL=13306 THOOH_TEST_MYSQL_PW=<pw> \
    go test ./pkg/tenant/ -run TestThreeIsolationStrategies -v
=== RUN   TestThreeIsolationStrategies
=== RUN   TestThreeIsolationStrategies/row_共享库加_tenant_id
=== RUN   TestThreeIsolationStrategies/schema_同实例换库名
=== RUN   TestThreeIsolationStrategies/db_独立库
--- PASS: TestThreeIsolationStrategies (0.06s)
    --- PASS: .../row_共享库加_tenant_id (0.02s)
    --- PASS: .../schema_同实例换库名 (0.01s)
    --- PASS: .../db_独立库 (0.01s)
PASS
ok  	github.com/x-thooh/thooh-admin/pkg/tenant	0.623s
```

每一档都做了三件事：`select database()` 确认池指向正确的库、写入一行、读回再删除。
row 那档的库是 `thooh-go`，schema 是 `acme`（**租户码就是库名**），db 是 `thooh_globex`（DSN 存在 ctl_tenant）。

## 2. 按租户迁移幂等

```text
$ go run ./cmd/migrate -f <cfg> -tenant=acme   # 第 1 次  exit=0
租户 acme 迁移完成：31 张表
$ go run ./cmd/migrate -f <cfg> -tenant=acme   # 第 2 次  exit=0
租户 acme 迁移完成：31 张表
（两次输出逐字相同）
```

31 = `allTables` 里带 model 的表数量（库里有 44 张，其余 13 张没有 model，只能手写 DDL）。

## 3. 一次真库才暴露的问题：模型没钉列宽，AutoMigrate 把列改成 longtext

第一次跑 `-tenant=acme` 直接失败：`Error 1170: BLOB/TEXT column 'username' used in key
specification without a key length`。原因是 gorm 对没写 `type` 的 `string` 字段按
**longtext** 处理，而 `ctl_platform_user` 上有 `uk_username`、`sys_user` 上有
`idx_tenant_username`（T-66 加的）——MySQL 不允许无长度前缀的 TEXT 进索引。

处理：把参与索引的列在 model 里钉死类型（`username varchar(32)`、`monum varchar(16)`、
`email varchar(32)`、`tenant_id varchar(32)`）。这不是「为了过迁移」的补丁：
**一个列参与了索引，它的类型就不该由 gorm 猜。** T-66 加索引时没考虑这一点，
静态门禁也看不出来——索引在 dump 里、类型在 model 里，两边从来没有对账。

同类风险仍在：`mon_login_log.username`（varchar(36)）等没参与索引的字符串列，
AutoMigrate 会把它们安静地改成 longtext。要根治得有一条「dump 列类型 ↔ model tag」的
对账断言，登记在 T-70 里一起做。

## 四项契约（goal 验收口径）

① 停机条件的命令与完整输出：见上文各节，均为真跑（真 MySQL 8.0.46 或真进程）。
② `make check-all` 退出码：**0**（`0 ERROR, 11 WARN`）。
③ 新增断言的命中数：本任务不新增断言（它的验收是停机条件本身），门禁相关域 0 命中
④ `make evidence` 产物：`.harness/deliverables/evidence/verify-20261207T121648Z.txt`（内含命令、UTC 时间、`# commit:` 与完整输出）。
