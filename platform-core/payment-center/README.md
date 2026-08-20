# payment-center

统一支付服务：把 `admin-api/pkg/payment` 里的支付渠道抽象（含宝付银行卡协议
支付客户端）独立成一个服务。

## 2026-08-12：写出来了，但这是这轮里风险最高的一项，请仔细看这份 README 再动

## 现状与范围

**`pkg/payment/` 下面的文件是原样复制的，一个字节都没改**（`provider.go`、
`subscription.go`、`mock.go`、`baofu/client.go`、`baofu/provider.go`、
`baofu/provider_test.go`——只有 `baofu/provider.go` 和 `baofu/provider_test.go`
里各改了一行 import 路径，从 `admin-api/pkg/payment` 换成这个新模块自己的路径，
逻辑一个字符都没动）。写这份代码之前用 `diff` 挨个核对过，复制阶段确认是逐字节
相同的。

这么做是因为：`baofu/client.go` 里是真的 RSA 签名逻辑（`SignRSA`/`VerifyRSA`，
`SHA1withRSA`，参数按 key 排序后拼接），`baofu/provider.go` 里的
`PreBindCard`/`ConfirmBindCard`/`ProtocolPay` 会经手身份证号、银行预留手机号、
银行卡号，`ProtocolPay` 是真的代扣。这类代码"重写一遍"或者"顺手改进一下"的风险
极高，而这个沙盒环境没有 Go 工具链、外网也拉不到依赖，没法编译、更没法拿宝付的
沙箱环境实测——所以策略是**只做机械搬运，业务/签名逻辑一行不碰**，新写的代码
只有 HTTP 路由这一层（`internal/handler/routes.go`），职责仅仅是把 JSON 请求体
解析成 `pkg/payment` 里已经定义好的 Req struct，再原样调用，不重新实现任何
金额换算或签名相关的东西。

**没做的事，全部是刻意留白：**

1. **`admin-api` 没有改动，一行代码都没碰**。`admin-api/pkg/payment` 原封不动
   留在原地，`admin-api` 现在还是进程内直接调用，没有切到走 HTTP 调这个新服务。
   这个新服务是 `admin-api/pkg/payment` 的一份独立部署副本，不是"唯一实现"——
   现在临时有两份代码共存，这是故意的，为了不让这次改动碰到任何还在跑的支付流程。
2. **结算/对账/退款单/发票/渠道管理这些没有搬**（`admin-api/internal/logic/payment/`
   下的 `settlementlogic.go`/`reconciliationlogic.go`/`refundlogic.go`/
   `invoicelogic.go`/`channellogic.go`/`transactionlogic.go`，2000+ 行）。
   查过这些代码：全部深度依赖 `admin-api` 自己的 `svc.ServiceContext`、
   `model.PaySettlement`/`PayTransaction` 等表——这些是 admin 后台的报表/对账
   业务逻辑，构建在"支付渠道"这个抽象之上，不是"支付渠道"本身，硬搬会把
   payment-center 变成 admin 专用的东西。这次只搬了 `pkg/payment/` 这一层
   （`Provider`/`Manager`/`baofu.Provider` 这个渠道抽象本身）。
3. **没有鉴权**。`ai-engine` 有 `X-Internal-Token`，`payment-center` 现在什么鉴权
   都没有——这个服务能发起银行卡代扣，比 ai-engine 敏感得多，生产部署前必须加
   鉴权（内部 Token / mTLS / 只挂内网），这次没做是因为鉴权方案本身也需要设计
   决策，不想在没法验证的环境里顺手加一个可能有漏洞的鉴权实现。
4. **没有做任何编译或运行验证**。这个沙盒没有 Go 工具链，`go build`/`go test`
   都没跑过。

## 在动它之前，你必须做的事

按风险从低到高：

1. `cd platform-core/payment-center && go build ./...`，先确认能编译
2. **`go test ./pkg/payment/...`**——`baofu/provider_test.go` 里
   `TestSandboxMonthlyFlow` 是原来就有的测试，跑的是 `Sandbox: true` 模式
   （不请求真实网关，走 `sandboxResp` 模拟），覆盖了预绑卡→确认绑卡→首次代扣→
   续费代扣→解绑的完整链路。这个测试通过只能说明"复制过程没有破坏原有逻辑"，
   **不能**说明跟宝付真实网关对接没问题（签名格式、字段编码这些只有拿宝付的
   真实沙箱环境测才能确认）
3. 如果准备真的对接宝付：去宝付的商户后台申请沙箱测试账号，把
   `etc/payment-center.yaml` 里的 `MemberId`/`TerminalId`/密钥路径换成沙箱值，
   `Sandbox: false` + `Enabled: true`，用宝付沙箱环境走一遍真实请求（不是这份
   代码里内置的 `sandboxResp` 模拟），确认签名、金额（分转元）、回调解析都对得上
   宝付的真实响应格式
4. 确认没问题后，再考虑要不要让 `admin-api` 切过来调用这个服务（见下面
   「要不要真的切」）

## 接口

OpenAPI 契约：[`shared-libs/contracts/payment-center.openapi.yaml`](../../shared-libs/contracts/payment-center.openapi.yaml)
（从源码手工核对出来的，没有跑起来反推过；里面特别标注了响应体字段是
PascalCase 不是 snake_case——`pkg/payment` 的 Resp struct 没写 JSON tag，这是
从 admin-api 逐字节复制过来带的既有行为，不是契约写错）。

跟宝付官方接口的关系：`channel` 传 `"baofu"`（不传默认也是 `"baofu"`，对齐
`admin-api` 现在的 `Payment.DefaultChannel` 配置）时，这几个接口分别对应宝付的
`txn_type`：

| 接口 | 说明 | 对应宝付 txn_type |
|---|---|---|
| `GET /health` | 健康检查 | - |
| `POST /internal/v1/pay/create` | 普通支付（内部会转成协议号直付，`payment_method` 传 `protocol_no=<协议号>`） | 08 |
| `POST /internal/v1/pay/refund` | 退款——**`baofu.Provider.Refund` 现在是占位实现**，直接返回 `pending`，没有真的调宝付退款接口，见 `pkg/payment/baofu/provider.go` 里的注释 | 未对接 |
| `POST /internal/v1/pay/query` | 查询交易状态 | 07 |
| `POST /internal/v1/pay/notify/:channel` | 网关异步回调（表单编码，不是 JSON，原样把 body 传给 `ParseNotify` 验签） | - |
| `POST /internal/v1/pay/protocol/prebind` | 预绑卡（发短信），入参含身份证号/银行卡号/预留手机号 | 01 |
| `POST /internal/v1/pay/protocol/confirm` | 确认绑卡，返回协议号 | 02 |
| `POST /internal/v1/pay/protocol/pay` | 用协议号代扣（首次或续费共用） | 08 |
| `POST /internal/v1/pay/protocol/unbind` | 解绑 | 04 |

Go 客户端见 [`shared-libs/go/pkg-payment-sdk`](../../shared-libs/go/pkg-payment-sdk)。

## 要不要真的切（给以后看）

`admin-api` 现在的账号密码登录/RBAC 逻辑和支付结算报表都还在用它自己那份
`pkg/payment`，短期内没有必须切换的理由——两份代码共存，`admin-api` 该怎么跑
还怎么跑。真要切的话：

1. `admin-api/internal/svc/servicecontext.go` 里 `payment.NewManager()` 那段
   改成用 `pkg-payment-sdk` 的 `Client` 替代 `PaymentManager`（或者做一层
   适配，让调用方代码不用大改）
2. 每一步都要先在 sandbox 模式下跑通，再挂宝付真实沙箱账号验证一遍，
   最后才考虑生产切换——支付相关的改动出问题是真金白银的事，不要图快
