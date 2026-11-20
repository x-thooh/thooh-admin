<!-- agents: scope=modules parent= -->
# modules/ — 业务功能模块

一个目录 = 一个可挂载的功能模块。契约在 `.harness/memory/decisions.md` 的 D-26；
本文件是它的可执行摘要，冲突时以 D-26 为准。

## 模块形状（四件事同时成立才算数）

1. 目录里有 `api.go`（gin handler）、`model.go`（gorm 模型 + `TableName()`）、
   `router.go`（`func Init(e *gin.Engine)`）。用 `make module-new NAME=<name>` 生成，
   三个文件按下面分层给好骨架。`scope=modules`
2. `router.go` 里**只**注册路由，业务写在 `api.go`/`service.go`；`service.go` 可选。`scope=modules`
3. 注册交给 `make module-new`：它把 import 与 `xxx.Init(e)` 写进 `app/admin/router.go` 的
   两段 `// codegen:imports begin/end` 与 `// codegen:modules begin/end`。**块内禁手改**
   ——下次生成会覆盖；块外照旧由人维护。手改的代价是「编译照过、路由静默不存在」。`scope=modules`
4. 模型要进 `cmd/migrate` 的迁移清单，全量表结构变更同步根目录 `thooh-go.sql`。
   无断言（人判）：AutoMigrate 覆盖不到的索引/约束改动只有 dump 能说清。

## 分层（D-26，单向依赖）

| 文件 | 层 | 硬约束 |
| --- | --- | --- |
| `api.go` | interface | **唯一允许 `import gin` 的地方**；只做入参绑定、调 service、出参包装 |
| `service.go` | application | **事务边界只在这里**；不 import gin，不拼 SQL |
| `model.go` | 持久化 | gorm 模型与查询；不 import gin，不做跨表补偿逻辑 |
| `domain.go` | 纯规则 | 可选；零框架 import（不 gin、不 gorm、不 mysql） |

`api → service → model/domain` 单向，不许 model 反向 import service。
`gin.Context` 只许出现在 `api.go`；把它传进 service/model 就是把分层作废。
`scope=modules`（断言 `LAY001`/`LAY002` 见能力矩阵 A2）

## 跨模块边界

只许三种引用：对方导出的共享模型包（如 `modules/sys/actor`）、`common/`、`pkg/`。
不许 import 对方 `api.go`/`service.go` 里的符号——那是把两个模块焊死，改一侧就断另一侧。
`modules/sys/actor` 这类只有 `model.go` 的目录是共享模型包，不是模块，不判形状。`scope=modules`

## 错误与事务

- 错误不吞：返回走 `common/r` 的统一结构；不许把 `err.Error()` 直接塞进响应（A5 的 `ERR001`）。
- 跨表写入要么全成要么全不成：事务开在 `service.go`，不许在 model 层靠 `defer`/`recover` 兜底
  （`SaveUser` 的回删补偿是存量欠账，不是范例）。
- 有外键的表，先写先决行再写引用行：`sys_role_actor`/`sys_post_actor` 都指向 `sys_actor(id)`，
  HEAD 里只有角色侧补了 `ensureActor`，岗位侧仍是坑（能力矩阵 A6）。

注释与用户可见文案一律中文。

改完跑 `make check`（modules 域是快域，秒级）；动了 `.go` 再加 `make check-all`。
