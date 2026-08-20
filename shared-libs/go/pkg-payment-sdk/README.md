# pkg-payment-sdk

`platform-core/payment-center` 的 Go 客户端。

## 先看这个

这个 SDK、还有它背后的 `payment-center` 服务，都还没有被 `admin-api` 或任何
其他服务实际调用。`admin-api` 现在的支付逻辑是进程内直接调用
`admin-api/pkg/payment`（一份跟 `payment-center/pkg/payment` 内容相同、逐字节
复制过来的独立副本），没有切过来走 HTTP。详细原因和风险说明见
[`platform-core/payment-center/README.md`](../../../platform-core/payment-center/README.md)——
那份 README 比这份更重要，涉及真实的银行卡协议支付和签名逻辑，接入前务必先读。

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

## 没有验证过

跟 `pkg-ai-sdk` 一样的情况：写这份代码的沙盒环境没有 Go 工具链、外网也拉不到
依赖，没跑过 `go build`。用之前：

1. 本地 `cd shared-libs/go && go build ./...`
2. 先把 `payment-center` 用 Sandbox 模式跑起来（见它的 README），用这个 SDK
   走一遍完整流程（预绑卡→确认绑卡→代扣→解绑），对一遍字段
3. **不要**跳过 `payment-center/README.md` 里"在动它之前你必须做的事"那几步，
   尤其是拿宝付真实沙箱账号验证这一步——这个 SDK 只是搬运字段的薄封装，
   底层签名/协议支付逻辑对不对，SDK 这层看不出来
