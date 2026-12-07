# 门记录：T-58 插件基座

- 时间：2026-12-07T19:15:12Z
- 结论：**通过**。21 个模块与 3 个定时任务 handler 进了同一张注册表；
  `app/admin/router.go` 里 `.Init(e)` 调用从 22 处降到 **0** 处；
  租户级插件开关能开能关，注册表里没有的名字被拒。
- 环境：本机 docker，MySQL 8.0.46（插件开关那条要真库）。

## 1. 注册表装配

```text
$ go test ./app/admin/ -run TestPluginWiring -v
--- PASS: TestPluginWiring (0.00s)
ok  	github.com/x-thooh/thooh-admin/app/admin	0.578s
```

用例在 package admin 里，import 它就会跑各模块（含 tesk）的 init()——这正是
「按 import 触发注册」的可验证形态。它断言：模块数 > 0、名字不重复、每个都有 Init、
Kind 都是 build、`ryTask.ryNoParams` 在任务注册表里。

```text
$ grep -cE "\.Init\(e\)" app/admin/router.go
0
```

## 2. 租户级插件开关（PLG003）

```text
$ THOOH_TEST_MYSQL=13306 THOOH_TEST_MYSQL_PW=<pw> \
    go test ./modules/tenant/ -run 'TestTenantPluginSwitch|TestPlatformUserAndOwner' -v
--- PASS: TestPlatformUserAndOwner (0.14s)
--- PASS: TestTenantPluginSwitch (0.02s)
ok  	github.com/x-thooh/thooh-admin/modules/tenant	0.709s
```

开关用例：注册一个探针插件 → 关掉 → 读回来是关的 → 再开 → 读回来是开的；
**不在注册表里的名字必须被拒**（否则开关表里的行会指向没人实现的东西）。
这条要读数据库，静态判不了，所以它是用例而不是 scope 里的断言。

## 3. 两条判据跟着改了形态

| 断言 | 原来 | 现在 |
| --- | --- | --- |
| `MOD003` | import 了模块就必须有 `alias.Init(` 调用 | 有 `alias.Init(` **或** 那个目录的 `plugin.go` 里调了 `plugin.Register` ——「挂」这件事从手写调用搬到了模块自己的 init |
| `MOD006` | codegen 标记块存在 | 保留。标记块的语义从「写 Init 调用」变成「写空白 import」 |

`make module-new` 跟着改：生成 `plugin.go`（含注册声明）并在标记块里写**空白 import**，
不再写 `.Init(e)`。生成器与门禁两边同时改，才没有「生成的模块注册不上」这条缝。

## 4. 判不了一半的

「租户关掉一个插件之后，它的路由真的不响应了」——注册表按 Deps 挂载发生在启动时，
而开关是运行时的表。两者**还没接上**：`PluginEnabled` 有实现、有用例，但路由挂载时
没有查它。这条缺口写在这里，不冒充做完；接上它属于 T-59（meta 层按租户生成路由）。

## 四项契约（goal 验收口径）

① 停机条件的命令与完整输出：见上文各节，均为真跑（真 MySQL 8.0.46 或真进程）。
② `make check-all` 退出码：**0**（`0 ERROR, 11 WARN`）。
③ 新增断言的命中数：`PLG001` 0 命中、`PLG002` 0 命中、`PLG003` 0 命中（`make check-all` 的 `tenant`/`identity`/`plugin` 三个域合计 0 条）
④ `make evidence` 产物：`.harness/deliverables/evidence/verify-20261207T121648Z.txt`（内含命令、UTC 时间、`# commit:` 与完整输出）。
