# pkg-notification-sdk

`platform-core/notification-center` 的 Go 客户端。**首个调用方已落地（2026-08-20）**：
`apps/photo-idphoto/api` 的短信验证码发送走 `SendSMS`（验证码的生成/校验仍留在
photo-api 进程内，notification-center 只负责送达），详见
[`platform-core/notification-center/README.md`](../../../platform-core/notification-center/README.md)。

## 用法

```go
import (
    "context"
    notificationsdk "github.com/lumen/superapp-shared-go/pkg-notification-sdk"
)

client := notificationsdk.NewClient("http://127.0.0.1:9006")

// 通用短信发送（photo-api 验证码走的就是这个，scene=verify_code）
_, err := client.SendSMS(context.Background(), &notificationsdk.SendSMSRequest{
    AppID:  "photo-idphoto",
    Mobile: "13800000000",
    Scene:  "verify_code",
    Params: map[string]string{"code": "123456"},
})

// 验证码全托管模式（生成/存储/校验都在 notification-center）：SendCode + VerifyCode
_, err = client.SendCode(context.Background(), &notificationsdk.SendCodeRequest{
    AppID:  "photo-idphoto",
    Mobile: "13800000000",
})

err = client.VerifyCode(context.Background(), &notificationsdk.VerifyCodeRequest{
    AppID:  "photo-idphoto",
    Mobile: "13800000000",
    Code:   "123456",
})
```

## 验证状态

2026-08-20 已随 `photo-idphoto/api` 本地 `go build` 通过。真实发送效果取决于服务端
注册的 Provider：`mock` 只打日志，`aliyun` 走真实短信（需要配齐密钥，见
notification-center README「接入阿里云短信」）。
