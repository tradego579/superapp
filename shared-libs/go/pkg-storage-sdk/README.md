# pkg-storage-sdk

`platform-core/storage-center` 的 Go 客户端。目前没有服务在用——
`apps/photo-idphoto/api` 还是本地磁盘存文件，没有切过来。详见
[`platform-core/storage-center/README.md`](../../../platform-core/storage-center/README.md)。

## 用法

```go
import (
    "context"
    storagesdk "github.com/lumen/superapp-shared-go/pkg-storage-sdk"
)

client := storagesdk.NewClient("http://127.0.0.1:9005")

up, err := client.PresignUpload(context.Background(), &storagesdk.PresignUploadRequest{
    AppID:    "photo-idphoto",
    Filename: "avatar.jpg",
})
// 把 up.UploadURL 返回给客户端，客户端直接 PUT 文件内容上去
```

## 没有验证过

没有在有 Go 工具链的环境里编译过。本地起一个 MinIO（见 storage-center 的
README）、跑通 `go build`，再用这个 SDK 走一遍直传+下载流程确认没问题。
