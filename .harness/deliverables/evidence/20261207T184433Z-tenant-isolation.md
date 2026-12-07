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
