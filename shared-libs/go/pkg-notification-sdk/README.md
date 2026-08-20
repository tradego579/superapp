# pkg-notification-sdk

`platform-core/notification-center` 的 Go 客户端。目前没有服务在用——
`apps/photo-idphoto/api`、`platform-core/auth-center` 仍然各自维护一份内存态
验证码逻辑，没有切过来。详见
[`platform-core/notification-center/README.md`](../../../platform-core/notification-center/README.md)。

## 用法

```go
import (
    "context"
    notificationsdk "github.com/lumen/superapp-shared-go/pkg-notification-sdk"
)

client := notificationsdk.NewClient("http://127.0.0.1:9006")

_, err := client.SendCode(context.Background(), &notificationsdk.SendCodeRequest{
    AppID:  "photo-idphoto",
    Mobile: "13800000000",
})

err = client.VerifyCode(context.Background(), &notificationsdk.VerifyCodeRequest{
    AppID:  "photo-idphoto",
    Mobile: "13800000000",
    Code:   "123456",
})
```

## 没有验证过

没有在有 Go 工具链的环境里编译过。本地跑通 `go build`，再用这个 SDK
走一遍发码/验码流程确认没问题（服务端目前只有 MockProvider，看的是日志有没有
打印出来，不会真的收到短信，见 notification-center 的 README「现状」）。
