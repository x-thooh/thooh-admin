# 门记录 20261204T142451Z — api 层错误出站收口（T-51）

批次：只做一类事——**让客户端看不到裸错误串**。契约变化是有意的，代价写在第 3 节。

## 改前基准（原样摘录）

主树 `make check-all`，2026-12-04（T-50 收尾后，commit `665181b`）：

```text
0 ERROR, 43 WARN  (scopes: entry, git, commit, cmd, workflow, hooks, budget, cicd,
modules, platform, secret, stale, state, worktree, build, baseline; mode: normal)
```

其中 platform 域 41 条：`ERR001` 26 个文件、`LAY002` 8（accepted 内）、`LAY001` 4、`TXN001` 1、`STL006` 1。

## 改后

命令：`make check-all`（树内）　退出码：0　证据：`deliverables/evidence/verify-20261204T142451Z.txt`
（`# commit: 3147505`）

```text
0 ERROR, 14 WARN  (… 同域清单 …)
```

14 条 = `LAY002` 8（accepted 内，未动）+ `LAY001` 4 + `TXN001` 1 + `STL006` 1。
**ERR001 归零**，其余与改前同源、一条没动。

## 1. 做了什么

新增 `app/core/utils/R/fail.go` 三个出口，api 层 128 处裸 `err.Error()` 全部收口：

| 出口 | 用在 | 客户端看到 | 原始错误去哪 |
| --- | --- | --- | --- |
| `R.FailErr(ctx, err)` | 数据库、Redis、IO 这类「环境出问题」 | `系统繁忙，请稍后重试`（code 500） | 服务端日志，带 method + path，不带请求体 |
| `R.FailParam(ctx, err)` | `ShouldBind` 失败、上传文件拿不到这类「请求不对」 | `请求参数不合法，请检查后重试` | 同上 |
| `R.FailResult(err)` | `panic(R.Result)` 路径（Recover 直接回给客户端） | 同上第一行 | 同上 |

顺带修掉 5 处**真缺陷**：`monitor/cache.go` 的错误分支只写了响应没 `return`，随后又写一次成功
响应——同一个请求写两个 JSON，gin 会报 `superfluous WriteHeader` 并把两段拼在一起。这类缺陷
不是「文案不好看」，是客户端拿到半截错误 + 半截成功。

## 2. 契约变化的代价（这条必须有人签字）

改前客户端收到的是 `sql: no rows in result set`、`dial tcp 10.0.3.7:6379: connect: connection
refused` 这类原文。改后统一成两句稳定文案。权衡：

- **得到**：内网地址、SQL 片段、表名不再出站；文案可稳定匹配；前端以后能按 `code` 分支。
- **放弃**：用户从提示里直接看到原因的便利。排查必须去看服务端日志——所以 `FailErr` 里那句
  `log.Printf` 不是装饰，删了就等于把原因彻底丢掉。
- **判据**：`code` 仍是 500、`msg` 仍是字符串，响应**结构**没变，只有文案变了。前端产物里
  没有按 `msg` 内容分支的逻辑（`grep` 过 `web/admin/static/js`：只有 `i.code` 与兜底 `i.msg`），
  所以文案变化不会让某个分支静默失效。

## 3. 断言也一起改（不改就等于留绿灯）

- `ERR001` 从 WARN 升 **ERROR**：清干净还留在 WARN 档，下一次裸透传没人拦。
- 判据收窄到「响应构造」，日志落点（`log.` / `lolog.` / `LoginInfoAdd` / `fmt.Print` / `fmt.Errorf`）
  不算——原始错误留在日志里是对的，把它一起判掉等于鼓励删排查线索。反向样本 `ERR001b` 守这条。
- `platform.py` 撞 300 行额度（`BUDGET001`），删掉重述段落压回 300 行，没调额度。
- 矩阵 A5 的复核命令原来数全仓 `err.Error()`（223 → 51），改成数「api 层非日志落点」，期望 **0**。
  `PLT002` 当场抓到数字漂移——这正是它存在的理由。

## 4. 反向验证

| 验的什么 | 怎么验 | 结果 |
| --- | --- | --- |
| 断言会报 | `make selftest` 的 `ERR001` / `ERR001c` | 报 |
| 断言不误报 | `ERR001b`（api 层写日志）、`ERR001n`（service 层写日志） | 不报 |
| 就算漏了，客户端也看不到 | `app/core/utils/R/fail_test.go` 三条单测：注入 `dial tcp 10.0.3.7:6379…` 与 `sql: no rows…`，断言响应体不含内网地址 / SQL 片段 / `code` 仍是 500 | `go test ./app/core/utils/R/` 3 passed |
| 没改坏 | `make build` / `make vet` / `make test` | 全 0 |

## 5. 顺带修掉的一条假阳：STL003 判错了对象

改完之后 `make check-all` 冒出一条 `STL003 docs/ 落后 14 天`。核对：`swag init` 重新生成的
`swagger.json` 与仓库里那份**逐字节相同**（paths 8、definitions 3 都不变），也就是说文档根本没过期。
根因是 `STL003` 拿「碰过这些文件的最后一次提交」当注解变更时间，而 T-51 改的是 handler 正文、
一个注解都没动。改成 `git log -G@Router`——只有 diff 里出现过 `@Router` 行的提交才算改注解。
反向样本 `STL003`（注解今天改、docs 20 天前生成 → 报）与 `STL003n`（注解 20 天前定、今天只改正文
→ 不报）用真实 git 提交加回填日期造现场，不改 mtime、不 mock 时钟。

## 判不了（不冒充通过）

- **前端实际显示**：静态核对只能证明「产物里没有按 msg 分支的逻辑」。真机点一遍错误路径才算验完，
  本轮没起容器（`C1` 判不了，与本批无关）。
- `LAY001`（4 个 model 文件 import gin）、`TXN001`（`SaveUser` 的 defer 补偿）、`STL006`
  （`/profile` 挂载点不存在）：都是 WARN，本轮一条没动，留给 T-53。
- 矩阵 A5 的另一半「错误码是否统一、客户端能否按类型分支」仍无断言——`code` 只有 200/500 两种，
  按类型分支的前提还不存在。人判。

## commit

- `873cb8a` 收口 api 层错误出站：裸 err.Error() 换成 R.FailErr
- `3147505` 修 STL003 的判据：只算改过 @Router 行的提交
