# pkg-ai-sdk

`platform-core/ai-engine`（Python FastAPI 服务）的 Go 客户端。契约见
[`shared-libs/contracts/ai-engine.openapi.yaml`](../../contracts/ai-engine.openapi.yaml)。

## 现状：这个 SDK 现在没有服务在用

写这个 SDK 之前查过 `apps/photo-idphoto/api`，发现它并**没有**通过 HTTP 调
`ai-engine`——它在 `internal/ai/`（`ai.go`/`matting.go`/`quality.go`/`idphoto.go`/
`tools.go`/`face.go`，约 925 行）里直接用 [`onnxruntime_go`](https://github.com/yalue/onnxruntime_go)
调本地 ONNX 模型，自己重新实现了一遍抠图、证件照生成、质量检测、人脸检测，
跟 `ai-engine` 是两份完全独立、互不调用的实现。

也就是说，根目录 ROADMAP 里原来"把 `photo-idphoto/api` 里手写的调用代码换成 SDK"
这句话的前提不成立——没有"手写的调用代码"可换，因为现在压根没在调这个服务。

这个 SDK 目前的定位是：**给以后新 App 想直接调中台 `ai-engine`、不想自己重新接
onnxruntime 时用**。要不要把 `photo-idphoto/api` 也切过来跟 `ai-engine` 合并成
一份实现，是另一个需要单独评估的架构决定，不是这次顺手做的事：

- 好处：模型/算法只维护一份，升级/调参不用两边同步改
- 代价：`photo-idphoto/api` 现在是纯 Go 二进制、模型推理进程内完成；切到 HTTP 调用
  `ai-engine` 之后多了一次网络跳转 + 一个新的独立部署单元（`ai-engine` 本身要单独
  起进程、装 Python 环境、下模型文件），相当于把"进程内函数调用"变成了"服务间调用"，
  延迟、可用性、部署复杂度都会变

## 用法

```go
import (
    "context"
    aisdk "github.com/lumen/superapp-shared-go/pkg-ai-sdk"
)

client := aisdk.NewClient("http://127.0.0.1:8001", "dev-internal-token")

req := aisdk.NewIdPhotoRequest("/data/in.jpg", "/data/out")
req.Background = "red"

result, err := client.GenerateIdPhoto(context.Background(), req)
if aisdk.ModelNotReady(err) {
    // 服务端分割模型没加载（模型文件缺失），按降级处理
}
```

## 没有验证过

这份代码是在一个没装 Go 工具链、外网也拉不到 Go module 依赖的沙盒环境里写的，
没跑过 `go build`/`go vet`，也没有对着真正跑起来的 `ai-engine` 实测过。用之前：

1. 本地 `cd shared-libs/go && go build ./...` 确认能编译
2. 起一个真的 `ai-engine`（见 `platform-core/ai-engine/README.md`），实测
   `Health`/`CheckQuality`/`GenerateIdPhoto` 几个接口，确认字段解析对得上
3. 如果本地把 `ai-engine` 的 `uvicorn` 跑起来了，建议访问它的 `/openapi.json`
   （当前 `docs_url=None` 关掉了 `/docs`，但 `/openapi.json` 默认还在），跟
   `ai-engine.openapi.yaml` 对一遍，这份契约是照着源码手工核对的，不是运行时生成的
