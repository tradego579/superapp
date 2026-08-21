# pkg-payment-sdk

`platform-core/payment-center` 的 Go 客户端。

## 先看这个

**调用方**：`admin-api` 在 `Payment.CenterURL` 配置非空时（remote 模式）通过这份
SDK 把创建支付/查询/回调验签解析转发给 `payment-center`；未配置时走进程内 local
模式。详细机制和风险说明见
[`platform-core/payment-center/README.md`](../../../platform-core/payment-center/README.md)——
那份 README 比这份更重要，涉及真实的银行卡协议支付和签名逻辑，接入前务必先读。

**字段命名注意**：`payment-center` 的响应 data 直接序列化 `pkg-payment` 的
Resp struct，而那些 struct 没有写 JSON tag，线上字段是 PascalCase
（`TransactionNo`、`PayURL`……），不是 snake_case。本 SDK 所有 Result struct 的
json tag 按服务端实际行为写 PascalCase，请求体才是 snake_case——不要"顺手统一"，
改了会解不出真实响应。契约见
[`shared-libs/contracts/payment-center.openapi.yaml`](../../contracts/payment-center.openapi.yaml)。

## 用法

```go
import (
    "context"
    paymentsdk "github.com/lumen/superapp-shared-go/pkg-payment-sdk"
)

client := paymentsdk.NewClient("http://127.0.0.1:9004")

resp, err := client.ProtocolPay(context.Background(), &paymentsdk.ProtocolPayRequest{
    ProtocolNo: "已签约的协议号",
    AmountYuan: 29.9,
    GoodsName:  "连续包月",
})
```

## 验证状态

- `cd shared-libs/go && go build ./...` 已过（2026-08-20）。
- admin-api remote 模式的 create/query/notify 链路已在本机端到端冒烟通过
  （payment-center sandbox 配置 + admin-api `CenterURL` 指向本机 9004）。
- 协议支付（预绑卡→确认绑卡→代扣→解绑）目前只跑通过 payment-center 内置的
  sandbox 模拟，**没有**拿宝付真实沙箱账号验证过——这个 SDK 只是搬运字段的
  薄封装，底层签名/协议支付逻辑对不对，SDK 这层看不出来。接真实渠道前必须
  按 payment-center README「在动它之前你必须做的事」走一遍。
