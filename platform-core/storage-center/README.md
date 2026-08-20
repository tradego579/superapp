# storage-center

对象存储网关：按 `app_id` 前缀隔离 + 签发直传/下载 URL。选型 MinIO（自建，
S3 协议兼容，理论上也能指向阿里云 OSS/腾讯云 COS 的 S3 兼容 endpoint，
没有实测过云厂商那边）。

## 2026-08-12：v1 已写出来，没有服务在用

## 现状与范围

这是从零新建的服务——跟 payment-center 不一样，这次没有"复制现有代码"这回事：
查过 `apps/photo-idphoto/api`，它现在是本地磁盘直存（`Storage.UploadDir` 配置项，
`internal/handler/routes.go` 里 `uploadFile`/`serveUpload` 直接读写本地文件系统），
`admin-api/pkg/storage/` 目录之前就是空的，没有任何对象存储代码可抄。所以这次
是真正意义上的"设计 + 实现"，不是"照抄搬家"。

风险比 payment-center 低很多（没有真实签名算法要手写——直传/下载 URL 的签名
由官方 `minio-go` SDK 处理，这个服务只是调用 SDK 提供的
`PresignedPutObject`/`PresignedGetObject`，没有自己实现 AWS SigV4），但也是全新
代码，同样没有编译验证过，同样需要你在本地把它跑起来实测。

**没做的事：**

1. `apps/photo-idphoto/api` 的本地磁盘上传逻辑没有改动，一行代码都没碰。
   这个服务是新增的能力，不是替换。
2. 没有鉴权（跟 storage-center 目前的 `presign-upload`/`presign-download`/
   `delete` 都是内部接口，没加 Token 校验，部署时只挂内网或加网关鉴权）
3. "每个 App 一个 bucket"没有做，用的是"一个 bucket 里按 `app_id` 前缀分目录"
   （`ObjectKey` 函数：`<app_id>/<日期>/<uuid>.<ext>`）。原因见
   `internal/svc/servicecontext.go` 里的注释：前缀方案在云 OSS 的权限模型下
   通常比"动态建 bucket"更容易配置最小权限（不用给这个服务的密钥"建 bucket"
   这么大的权限）
4. 依赖了一个新的 Go 包 `github.com/minio/minio-go/v7`，`go.mod` 里锁的版本号
   是估的（写代码时没有网络访问不到 Go module proxy 去确认真实存在的版本号），
   本地跑 `go mod tidy` 会自动改成实际可用的版本，不用手动改

## 跑起来（本地用 Docker 起一个 MinIO 最快）

```bash
# 起本地 MinIO（控制台在 :9001，账号密码见下面 docker run 的环境变量）
docker run -p 9000:9000 -p 9001:9001 \
  -e MINIO_ROOT_USER=minioadmin -e MINIO_ROOT_PASSWORD=minioadmin \
  minio/minio server /data --console-address ":9001"

cd platform-core/storage-center
go mod tidy   # 拉真实的 minio-go 版本号
go build ./...
go run . -f etc/storage-center.yaml
```

跑起来之后拿 `curl` 走一遍最小验证：

```bash
curl -X POST localhost:9005/internal/v1/storage/presign-upload \
  -d '{"app_id":"photo-idphoto","filename":"test.jpg","content_type":"image/jpeg"}'
# 拿返回的 upload_url 试着 PUT 一个文件上去，再拿 object_key 走一遍 presign-download 确认能下载下来
```

## 接口

OpenAPI 契约：[`shared-libs/contracts/storage-center.openapi.yaml`](../../shared-libs/contracts/storage-center.openapi.yaml)
（从源码手工核对出来的，没有跑起来反推过）。

| 接口 | 说明 |
|---|---|
| `GET /health` | 健康检查 |
| `POST /internal/v1/storage/presign-upload` | 入参 `{app_id, filename, content_type}`，返回直传 URL（PUT） |
| `POST /internal/v1/storage/presign-download` | 入参 `{app_id, object_key}`，`PublicBaseURL` 配了就直接拼公开 URL，没配就签一个临时下载 URL |
| `POST /internal/v1/storage/delete` | 入参 `{app_id, object_key}` |

Go 客户端见 [`shared-libs/go/pkg-storage-sdk`](../../shared-libs/go/pkg-storage-sdk)。

## 要不要真的切（给以后看）

`apps/photo-idphoto/api` 要切到这个服务，大致是：上传流程从"客户端把文件传给
`photo-idphoto/api`，`photo-idphoto/api` 存本地磁盘"改成"客户端先问
`photo-idphoto/api` 要一个直传 URL（`photo-idphoto/api` 内部调
`pkg-storage-sdk`），客户端直接 PUT 到对象存储，不再经过 `photo-idphoto/api`
中转"。这个改动涉及前端（`uniapp-core`/`sheep`）的上传组件也要跟着改调用方式，
不是后端单边能完成的，建议单独排期、单独测试，不要和别的改动混在一起做。
