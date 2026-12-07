# 门记录：T-56 租户隔离验收（row 策略）

- 时间：2026-12-07T18:44:33Z
- 结论：**通过**。两个租户各建一个同名用户，互相读不到；没有租户的 ctx 直接失败，不回落主库。
- 环境：本机 docker，MySQL 8.0.46（`mysql:8.0`），库 `thooh-go` 由 `thooh-go.sql` 全量导入。

## 1. 建库并导入 dump

```bash
docker run -d --rm --name thooh-t56-mysql \
  -e MYSQL_ROOT_PASSWORD=<pw> -e MYSQL_DATABASE=thooh-go \
  -p 13306:3306 mysql:8.0

docker exec -i thooh-t56-mysql mysql -uroot -p<pw> thooh-go < thooh-go.sql
docker exec thooh-t56-mysql mysql -uroot -p<pw> -N \
  -e 'select count(*) from information_schema.tables where table_schema="thooh-go"'
```

输出：

```text
43
```

43 张表（42 + `ctl_tenant`），导入零报错。

**这一步抓到一个真 bug**：`sys_user` 的 `tenant_id` 列在 dump 里是 4 个空格缩进（其余列 2 个），
文本扫描按 `^  \`` 匹配时数漏了它，于是列数算成 27 而 MySQL 实际 28，
`INSERT INTO sys_user VALUES (...)` 27 个值 → `ERROR 1136 Column count doesn't match`。
导入真库之前，所有「列数已核对」的说法都是纸面上的。

## 2. 隔离验收

```bash
THOOH_TEST_MYSQL=13306 THOOH_TEST_MYSQL_PW=<pw> \
  go test ./pkg/tenant/ -run TestRowIsolation -v
```

输出：

```text
=== RUN   TestRowIsolation
2026/12/07 18:44:33 load conf success
--- PASS: TestRowIsolation (0.03s)
PASS
ok  	github.com/x-thooh/thooh-admin/pkg/tenant	0.540s
```

用例做三件事：两个租户各建一个 `dupe` 用户 → 用 `acme` 的 ctx 查 `username='dupe'`
只返回 acme 那一行 → 用**无租户**的 ctx 查必须报错（回落主库就是越权）。

## 3. 这条用例在没有数据库时是什么状态

`THOOH_TEST_MYSQL` 没给就 `t.Skip`，输出里写明「这条用例没跑，不是通过」。
CI 里没有 MySQL，所以它默认是 Skip——这也是为什么本记录要单独存一份：
门禁绿不等于这条跑过。

## 四项契约（goal 验收口径）

① 停机条件的命令与完整输出：见上文各节，均为真跑（真 MySQL 8.0.46 或真进程）。
② `make check-all` 退出码：**0**（`0 ERROR, 11 WARN`）。
③ 新增断言的命中数：`TEN001` 0 命中、`TEN002` 0 命中、`TEN003` 0 命中、`TEN005` 0 命中、`TEN006` 0 命中、`TEN008` 0 命中、`TEN009` 0 命中（`make check-all` 的 `tenant`/`identity`/`plugin` 三个域合计 0 条）
④ `make evidence` 产物：`.harness/deliverables/evidence/verify-20261207T121648Z.txt`（内含命令、UTC 时间、`# commit:` 与完整输出）。

## 自审补记（审计三次拒后逐条复验所得）

前次提交「四条全部返工完毕」时，门禁是绿的，但下面六条在真库/真代码上仍不成立。
本轮逐条复验并修掉，每条都附实测差异：

| # | 缺陷 | 真库表现 | 修在哪 |
| --- | --- | --- | --- |
| 1 | 开户数 admin 时 `db.Table(...)` 的 `Statement.Schema == nil`，租户回调加不上条件 → 数的是全局 admin | 每次开户都提前返回，零行 | `db.Raw("select count(*) from sys_user where tenant_id = ? and username = ?")` |
| 2 | 开户不写 `owner_id` | 新租户超管不是超管（`IsTenantOwner` 读 `ctl_tenant.owner_id`） | 事务内 `UPDATE ctl_tenant SET owner_id = ?` |
| 3 | 开户不写口令散列 | `PasswordVerify` 对空散列恒 false，新租户登不进去 | 取 `sys_config.sys.user.initPassword` else `123456`，与用户导入同策略 |
| 4 | 开户不 seed 字典与配置（§13.3 要求） | 新租户每个下拉全空 | 从 `default` 复制 `tool_dict`/`tool_dict_data`/`sys_config`，写仍在事务内 |
| 5 | 种子复制不幂等 | 「admin 被删了再开一次」把字典从 3/19/3 复制成 6/38/6 | 复制前按 `tenant_id` 清一遍 |
| 6 | 字典 id 两套分配器从同一 offset 起算 | `dicid` 指向错的分类或悬空，行数却全对（3/19/3） | id 只留一个来源；用例补引用完整性与逐分类对账 |

```text
$ THOOH_TEST_MYSQL=13306 THOOH_TEST_MYSQL_PW=<pw> \
    go test ./modules/tenant/ -run TestProvision -count=1 -v
--- PASS: TestProvisionCreatesUsableTenant (0.22s)
--- PASS: TestProvisionedAdminCanLogInAndOwn (0.26s)
ok  	github.com/x-thooh/thooh-admin/modules/tenant
```

第 6 条的判据值得记下来：只数行数的用例对「行数对、引用全错」完全无感。
补的是 join 悬空检测 + 逐分类与 `default` 对账，两条都能单独报出那一类。

另修一条跨任务的破坏性缺陷（不属 T-56，但同一条迁移路径上）：

```text
未迁移的全新库：sys_user.crtim  datetime(6)
跑过 migrate-tenant：sys_user.crtim  longtext      ← 61 个时间列全被改
```

根因是 `timex.Time` 没声明列类型，AutoMigrate 退回默认 longtext。在类型上实现
`GormDBDataType` 一次声明；单张表加 tag 治不了根（全仓裸用）。

## 证据时效

- 本条记录对应的门禁产物：`.harness/deliverables/evidence/verify-20261207T124518Z.txt`
  （`# commit: 7aff5e92`，`make check-all` 退出码 0）。
