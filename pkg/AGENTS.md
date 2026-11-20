<!-- agents: scope=pkg parent= -->
# pkg/ — 独立工具包

`mysql`、`redis`、`cache`、`logs`、`middleware`、`scheduler`、`strcase`、`ristretto`。
这里放**与业务无关**的连接、缓存与中间件；`pkg/mysql/mysql.go` 的 `sync.Once` 与连接池
参数来自 `common/config`，改池子大小先改 `config.yaml` 的 `max_*_conn`，别在这里写死。

依赖方向现状（不是愿望）：`pkg/cache/redisStore.go`、`pkg/scheduler/{task,cron}.go`、
`pkg/logs/logger.go` 四处 import `github.com/x-thooh/thooh-admin/app/...`，所以「pkg 不许依赖 app」
这条只能等人先把反向依赖清掉，再写成断言。清了之后要在 `.harness/memory/decisions.md` 立一条
并给 `scope=` 名字。无断言（人判）

## 表结构：dump 是主，migrate 只覆盖一小块

三件事各管一段，别混：

| 入口 | 管什么 | 覆盖范围 |
| --- | --- | --- |
| `thooh-go.sql` | **全新库的唯一来源**。`docker-compose` 用 initdb 挂进去，只在数据目录为空时执行 | 41 张表全部 + 样例数据 |
| `make migrate`（`cmd/migrate`） | 升级**已有库**的表结构 | 只有 3 张：`sys_group`、`sys_group_cate`、`sys_group_actor` |
| 服务启动 | 不改表（`AutoMigrate` 已从启动路径摘掉） | — |

所以「改了模型要做什么」取决于库是新是旧：新库改 `thooh-go.sql`；已有库除 `migrate` 覆盖的那
3 张表外，**其余表的变更必须手写 ALTER 或手工改 dump 后重建库**。`MIG001` 判的是
「model 的 `TableName()` 在 dump 里有没有建表语句」，判不出「migrate 覆没覆盖」——
后者是已知缺口，见看板 `T-43`。

改这里的文件必须跑 `make check-all`：`go vet` 在本轮抓到过 printf 参数用错
（`log.Printf("…:", err)` 少动词、`log.Printf(v)` 无格式串）、`string(int64)` 被当成
数字转字符串。这类错误编译通过、运行时才难看。`scope=build`
