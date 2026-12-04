# 门记录 20261204T170251Z — 写接口的输入校验与删除行数（T-46）

批次：只做一类事——**写接口的两处语义错误**：空请求体照单全收、删除返回「处理了几个 id」而不是
「删掉了几行」。范围按看板原文先只做 user，其余 17 个模块的同类写法见第 6 节。

## 改前基准（原样摘录）

主树 `make check-all`，2026-12-04（T-45 收尾后，commit `a076923`）：

```text
0 ERROR, 13 WARN  (scopes: entry, git, commit, cmd, workflow, hooks, budget, cicd,
modules, platform, secret, stale, state, worktree, build, baseline; mode: normal)
```

看板 T-46 记的实测（2026-12-03，T-43 那一轮顺手看到）：`POST /sys/user {}` 返回
`{"code":200,"data":"877228787691589"}`——建出一个几乎没有字段的用户；`DELETE /sys/user/zzz`
返回 `{"code":200,"data":1}`，那个 1 是「处理了 1 个 id」。

## 改后

命令：`make check-all`（树内）　退出码：0　证据：`deliverables/evidence/verify-20261204T170251Z.txt`

```text
0 ERROR, 10 WARN  (… 同域清单 …)
```

差额是主树本地产物（`SEC002`/`SEC005`/`PLT001`）与 `BLD002`（刷新证据后自愈）。**没有新欠**。

## 1. 改了什么

| 位置 | 改前 | 改后 |
| --- | --- | --- |
| `POST /sys/user` | `ShouldBindBodyWith` 成功就建——`{}` 也成功 | 绑定后过 `ValidateForCreate`：username / password / orgid 缺一就拒，文案点名缺哪个 |
| `DELETE /sys/user/{ids}` | 返回 `len(arr)`（处理了几个 id） | 返回 `SUM(RowsAffected)`（真正删了几行） |

校验为什么放在 model 层：它是**业务约束**（哪几个字段构成一个可用账号），与「从哪个协议解析来的」
无关。api 层只负责把 `*InvalidField.Msg` 翻成响应——**错误对象的 `Error()` 不进响应**，否则就是
ERR001 拦的那个形态（本轮的第一次提交就撞上了，见第 5 节）。

判据边界：只判「有没有」，不判「格式对不对」。邮箱格式与口令强度现在既没有约定也没有标准，
加进来就是猜——写进本条的范围外。

## 2. 实测（真容器、真库、改后二进制）

现场：`docker compose up -d mysql redis`（`thooh-go.sql` 初始化，41 张表），应用以 release 模式
跑在 :18080，连的是同一套库；token 与 redis 会话按 `jwt.go` 的 claim 结构造（登录要过图形验证码，
造 token 而不是猜验证码——这是本地验证，不是绕过线上鉴权）。

### 违规路径（改前会成功，改后必须拒）

```text
A 空 JSON 体  POST /sys/user  -d '{}'
  → {"code":500,"msg":"username 必填：它是登录账号，也是 sys_user 的唯一键"}
B 只给 username  -d '{"username":"x"}'
  → {"code":500,"msg":"password 必填：空口令建出来的账号谁都登不进"}
C 缺 orgid      -d '{"username":"x","password":"p"}'
  → {"code":500,"msg":"orgid 必填：空部门建出来的账号看不见任何数据"}

A/B/C 三次之后 select count(*) from sys_user → 9（基线 9，一行没多）
```

### 正对照（不许把好请求一起拒掉）

```text
D 三项齐了  POST /sys/user -d '{"username":"t46probe","password":"x","orgid":"o1000","name":"T46探针"}'
  → {"code":200,"msg":"成功","data":"877639632998469"}   用户数 9 → 10

E 删存在的 id   DELETE /sys/user/877639632998469
  → {"code":200,"msg":"成功","data":1}                    用户数 10 → 9
F 再删同一个 id → {"code":200,"msg":"成功","data":0}（幂等：第二次删不到任何行）
G 删不存在的 id DELETE /sys/user/zzz → {"code":200,"msg":"成功","data":0}
H 混合         DELETE /sys/user/<存在的>,zzz,nope → data: 1（只数真正删掉的那一行）
```

F/G/H 三条是这次改动的核心证据：改前它们都会返回 1 或 3，前端会当成功。

## 3. 单测

`modules/sys/user/validate_test.go` 五条：三项全缺、只缺 orgid、只填空格、三项齐了，以及每条
`*InvalidField` 的 `Field` 点名与 `Msg` 非空。`go test ./modules/sys/user/` 通过。

为什么还要单测：curl 只证明「这台机器上这次是对的」，单测钉住的是「空串与全空格等价」这类边界，
否则下一个人把 `TrimSpace` 删掉，curl 看不出来。

## 4. 判不了（不冒充通过）

- **其他 17 个模块的同类写法**：`grep -rn 'r.Ok(len(arr))'` 还有 17 处（mon/login、mon/oper、
  sys/role、sys/post、sys/config、sys/group、sys/org、sys/notice、sys/menu、sys/api、sys/groupc、
  tool/form、tool/num、tool/dict/main、tool/dict/data、demo/single/cate、demo/single/main）。
  它们是同一个缺陷，但按看板原文「范围先只看 user，其他模块同类写法按批处理」，本轮没动。
- **其他模块的空体校验**：同上，只做了 user。
- **前端真机**：本轮验的是 HTTP 响应语义，没在浏览器里点。前端把 `data` 当数字用（列表页的
  「已删除 N 条」），返回值从「处理数」变成「删除数」在成功路径上是同一个数字，失败路径才分叉。

## 5. 这一轮自己撞的两条门禁（记下来，都是断言在起作用）

1. **ERR001**：第一次实现用了 `R.ReturnFailMsg(err.Error())`，被当场拦下。改成结构化
   `*InvalidField{Field, Msg}`——`Msg` 是设计出来的契约文案，`Error()` 只给日志用。
   这正是 T-51 清到 0 之后升 ERROR 的价值：升档当天就发挥了作用。
2. **PLT002**：矩阵里「api 层非日志落点的 `err.Error()`」期望 0、实跑 1，同一处问题被两条断言
   从两个角度抓到（一条管代码形态，一条管矩阵数字与实跑一致）。

## commit

- `57c816f` 拦下空请求体，删除接口返回真实删除行数
