# 门记录：T-64 ctx 贯穿数据层

- 时间：2026-12-07T10:24:08Z（首版）· 2026-12-07T12:20Z（补四项契约）
- 结论：**通过**。`app/` 与 `modules/` 下直调全局句柄清零，`TEN002` 从 WARN 升 ERROR；
  `FindUserByName` 不再 panic；127 个函数贯穿 ctx。
- 环境：本机 macOS + Go 1.26.10；`make check-all` 含 `go build`/`go vet`/`gofmt`。

## 停机条件逐条核验（真跑）

```text
$ grep -rn "mysql\.MysqlDb()" --include=*.go app modules | wc -l
0

$ grep -A 10 'func FindUserByName' app/admin/model/system/sysUser.go | grep -c panic
0

$ grep -rn "tenant\.DB(" --include=*.go app modules | wc -l
265

$ python3 -c "import json;print(len(json.load(open('.harness/specs/tenant-bypass.json'))['entries']))"
9

$ go build ./...
（无输出，exit=0）
```

- 直调从 **254 处 / 38 个文件** 降到 **0**。
- 265 处 `tenant.DB(...)` 是新的唯一入口；9 条 `tenant.Platform()` 全部登记在
  `tenant-bypass.json`（越权入口可枚举）。
- `FindUserByName` 的 `panic(R.FailResult(err))` 已改成返回 error——panic 会被
  `gin.Recovery` 吞成 500，让「查不到人」看起来像「服务器崩了」。

## 贯穿是怎么做出来的

127 个函数的 ctx 是**编译器驱动**收敛的：反复 `go build` → 读
`not enough arguments in call to X` → 给 X 加 `ctx` 或给调用点补 `ctx, ` → 再 build，
73 轮收敛。人肉做同一件事的失败率远高于让编译器当检查表。

两处不是机械替换：
1. **定时任务**（`pkg/scheduler/cron.go`）跑在请求之外，身份是系统租户（D-40）。
2. **权限门**（`perm.go`）读的 `sys_api_rule`/`sys_api`/`sys_menu` 是平台资产（D-42），
   走 `tenant.Platform()` 而不是 `tenant.DB(ctx)`。

## 四项契约（goal 验收口径）

① 停机条件的命令与完整输出：见上「停机条件逐条核验」，五条命令均为真跑。
② `make check-all` 退出码：**0**（`0 ERROR, 11 WARN`）。
③ 新增断言的命中数：`TEN002` 在真实代码上 **0 命中**（`grep` 复核同为 0 处直调）；
   同域的 `TEN001`/`TEN004`/`TEN007`/`TEN011`/`TEN012` 与 `identity` 域七条合计 0 条。
④ `make evidence` 产物：`.harness/deliverables/evidence/verify-20261207T102408Z.txt`
   （内含命令、UTC 时间、`# commit: ad77d12` 与完整输出）。

## 判不了的一半

「ctx 真的从 HTTP 请求一路传到了 model 层」——静态只能证明**签名里有** ctx。
运行期的传递正确性靠 T-65 的真库登录用例（`TestSameUsernameTwoTenants`）间接覆盖：
那条走的是 `findUser(ctx, ...)` 这条真实链路。
