# 门记录 20261205T011917Z — 合进 main 之后复验业务契约

批次：只做一件事——**把验证契约里的业务实测在 main 上重跑一遍**。之前那三次实测（T-46 的空请求体、
T-47 的权限矩阵）都是在各自的任务树里做的，合并到 main 之后从没验过；`main` 的二进制是
`419bed0`，与任务树那份不是同一份编译产物。

## 为什么必须重跑

任务树里测通过 ≠ main 上通过。合并会改文件组合（T-45 的 migrate 清单、T-46 的校验、T-47 的规则表
同时进了 main），而三个改动互相有引用：`cmd/migrate/main.go` 的 `allTables` 里现在含
`sysapi.SysApiRule{}`，T-47 的规则表由 T-45 那套 migrate 通道承载。任一处合并冲突解错，单看
各自的树都发现不了。

## 现场

```text
docker compose up -d mysql redis（dump 初始化）
  → 42 张表（原 41 + sys_api_rule）
  → sys_api_rule 75 行
  → sys_user 9 行
main 二进制（go build .，45901922 字节）跑在 :18090，连同一套库与 redis
```

token 与 redis 会话按 `jwt.go` 的 claim 结构造（登录要过图形验证码；这是本地验证，不是绕过线上鉴权）。

## 契约逐条

### ① 空 JSON 体被拒

```text
基线 sys_user 9 行
POST /sys/user  -d '{}'
  → {"code":500,"msg":"username 必填：它是登录账号，也是 sys_user 的唯一键"}
事后 sys_user 9 行（一行没多）
```

### ② `DELETE /sys/user/zzz` 返回 0 行

```text
DELETE /sys/user/zzz
  → {"code":200,"msg":"成功","data":0}
```

### ③ 权限规则能按 path+method 查到

真库查询（不是读文件）：

```text
method   path                    perm
DELETE   /sys/user/:ids          system:user:remove
POST     /sys/user               system:user:edit
PUT      /sys/user               system:user:edit
PUT      /system/user/resetPwd   system:user:password
```

运行时验证（规则真的生效，不只是查得到）：

```text
admin POST   /sys/user      → {"code":500,"msg":"username 必填…"}      规则命中，进到 handler
zl    POST   /sys/user      → {"code":500,"msg":"没有权限执行该操作"}      规则命中，被门拒
zl    DELETE /sys/user/x    → {"code":500,"msg":"没有权限执行该操作"}
admin DELETE /sys/user/x    → {"code":200,"msg":"成功","data":0}
```

`zl` 只有 bpmbus 权限，`system:user:edit` / `:remove` 都不在它手里——被拒是规则生效的正面证据。
`admin` 走 `IsAdmin → *:*:*` 短路，与旧行为一致。

## 结论

main 上三条业务契约全部复现，与任务树里的实测一致。**这一条之前缺证据，现在补上了。**

## 清理

`docker compose down -v`（卷一起删），`pkill` 应用进程，删临时二进制与 token；
`git status --porcelain` 为空。

## 判不了（不冒充通过）

- **前端真机**：三轮实测都是 HTTP 响应语义，没有在浏览器里点。前端把 `data` 当数字用
  （列表页「已删除 N 条」），成功路径上「处理数」与「删除数」是同一个数字，只有失败路径分叉。
- **多实例**：单容器单实例，规则缓存的 30 秒 TTL 在并发下的一致性没验。
