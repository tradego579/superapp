# payment-center

统一支付服务：支付渠道抽象（含宝付银行卡协议支付客户端）独立成一个服务。
支付实现代码全仓库只有一份：`shared-libs/go/pkg-payment`（本服务通过
`replace github.com/lumen/superapp-shared-go => ../../shared-libs/go` 引用）。

**这个服务涉及真实资金和银行卡信息，改动前请把这份 README 读完。**

## 现状与范围（2026-08-20 支付边界收敛后）

**本服务自己的 `pkg/payment` 已删除**，改为引用共享库 `shared-libs/go/pkg-payment`
（内容就是 admin-api 那份较新的支付库，含 `Manager.SetResolver` 动态兜底、
alipay 命名 provider / `ParseChannelConfig`、修过的签名逻辑；签名/验签代码
一个字符没改，只做了物理移动和 import 路径替换）。HTTP 路由层
（`internal/handler/routes.go`）职责不变：把请求解析成 pkg-payment 的 Req
struct 再原样调用，不重新实现任何金额换算或签名逻辑。

**渠道配置加载**：`etc/payment-center.yaml` 配了 `DB.DataSource`（admin 库）时，
支付宝渠道跟 admin-api 一样从 `pay_channels` 表按 code 动态解析
（fallback + loader + resolver，见 `internal/svc/servicecontext.go`）；没配 DB
则只用 yaml 里的静态渠道（本地开发/兜底）。渠道的增删改永远在 admin-api，
本服务对这张表只读。

**仍然成立的风险提示（每一条都很重要）：**

1. **没有鉴权**。`ai-engine` 有 `X-Internal-Token`，`payment-center` 现在什么鉴权
   都没有——这个服务能发起银行卡代扣，比 ai-engine 敏感得多，生产部署必须只挂
   内网/加网关层鉴权，不要直接暴露公网。
2. **宝付退款是占位实现**：`baofu.Provider.Refund` 直接返回 `pending`，没有真的
   调宝付退款接口，见 `shared-libs/go/pkg-payment/baofu/provider.go` 里的注释。
   接真实退款之前不要在生产依赖 `/internal/v1/pay/refund`。
3. **结算/对账/退款单/发票/渠道管理这些永远留在 admin-api**
   （`admin-api/internal/logic/payment/`，2000+ 行报表/对账业务逻辑），本服务
   只有"支付渠道"这一层抽象。
4. 沙箱跳过验签是既有行为：`Sandbox: true` 且未配支付宝公钥时 `VerifyNotify`
   直接放行（见共享库 `alipay/client.go`）。生产配置必须 `Sandbox: false` +
   配齐真实密钥，否则回调验签形同虚设。

## admin-api 怎么切过来（已实现，开关在 admin-api 侧）

`admin-api` 的 `Payment.CenterURL` 配置项就是切换开关：留空（默认）= 进程内
local 模式，行为跟收敛前完全一致；填上本服务地址（如 `http://127.0.0.1:9004`）
= remote 模式，创建支付/查询/回调验签解析经 `pkg-payment-sdk` 走 HTTP 调本服务，
流水/订单落库、结算/退款/发票报表仍留在 admin-api。两种模式编译的是同一份
共享支付库。生产回滚只需把 `CenterURL` 清空。

注意：admin-api 的对外回调 URL（`/api/v1/pay/notify/alipay` 等）不变，
nginx/支付宝后台不用改——remote 模式下只是 admin-api 内部把验签解析转发给
本服务，本服务返回解析结果，admin-api 自己负责落库和给支付宝回 `success`/`fail`。

## 在动它之前，你必须做的事

按风险从低到高：

1. `cd platform-core/payment-center && go build ./... && go test ./...`，
   再 `cd shared-libs/go && go test ./pkg-payment/...`——
   `baofu/provider_test.go` 里 `TestSandboxMonthlyFlow` 跑的是 `Sandbox: true`
   模式（不请求真实网关，走 `sandboxResp` 模拟），覆盖了预绑卡→确认绑卡→
   首次代扣→续费代扣→解绑的完整链路。这个测试通过只能说明"搬运过程没有破坏
   原有逻辑"，**不能**说明跟宝付真实网关对接没问题（签名格式、字段编码这些
   只有拿宝付的真实沙箱环境测才能确认）
2. 如果准备真的对接宝付：去宝付的商户后台申请沙箱测试账号，把
   `etc/payment-center.yaml` 里的 `MemberId`/`TerminalId`/密钥路径换成沙箱值，
   `Sandbox: false` + `Enabled: true`，用宝付沙箱环境走一遍真实请求（不是这份
   代码里内置的 `sandboxResp` 模拟），确认签名、金额（分转元）、回调解析都对得上
   宝付的真实响应格式
3. 生产切换 admin-api 到 remote 模式时：先在沙箱配置下端到端跑通
   （创建→回调→查询），再灰度——支付相关的改动出问题是真金白银的事，不要图快

## 接口

OpenAPI 契约：[`shared-libs/contracts/payment-center.openapi.yaml`](../../shared-libs/contracts/payment-center.openapi.yaml)
（里面特别标注了响应体字段是 PascalCase 不是 snake_case——`pkg-payment` 的
Resp struct 没写 JSON tag，这是既有行为，不是契约写错；`pkg-payment-sdk`
的反序列化按 PascalCase 对齐）。

跟宝付官方接口的关系：`channel` 传 `"baofu"`（不传默认也是 `"baofu"`，对齐
`admin-api` 现在的 `Payment.DefaultChannel` 配置）时，这几个接口分别对应宝付的
`txn_type`：

| 接口 | 说明 | 对应宝付 txn_type |
|---|---|---|
| `GET /health` | 健康检查 | - |
| `POST /internal/v1/pay/create` | 普通支付（内部会转成协议号直付，`payment_method` 传 `protocol_no=<协议号>`） | 08 |
| `POST /internal/v1/pay/refund` | 退款——**占位实现**，直接返回 `pending`，见上面风险提示 | 未对接 |
| `POST /internal/v1/pay/query` | 查询交易状态 | 07 |
| `POST /internal/v1/pay/notify/:channel` | 网关异步回调（表单编码，不是 JSON，原样把 body 传给 `ParseNotify` 验签） | - |
| `POST /internal/v1/pay/protocol/prebind` | 预绑卡（发短信），入参含身份证号/银行卡号/预留手机号 | 01 |
| `POST /internal/v1/pay/protocol/confirm` | 确认绑卡，返回协议号 | 02 |
| `POST /internal/v1/pay/protocol/pay` | 用协议号代扣（首次或续费共用） | 08 |
| `POST /internal/v1/pay/protocol/unbind` | 解绑 | 04 |

Go 客户端见 [`shared-libs/go/pkg-payment-sdk`](../../shared-libs/go/pkg-payment-sdk)。
