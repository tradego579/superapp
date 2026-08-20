# notification-center

短信统一收发服务。v1（2026-08-12），跟 auth-center/payment-center/storage-center
同一批产出，**同样没有在装 Go 的环境里编译验证过**（这个沙盒没有 Go 工具链），
用法参见根 README「还没做、需要人工在本地验证的事」。

## 现状：没有真实短信网关

调研过 `apps/photo-idphoto/api`、`platform-core/auth-center`、
`platform-core/admin-console/admin-api` 全部代码和配置，**这个仓库里目前没有任何
一处真实调用短信/推送供应商 API 的代码**：

- `photo-idphoto/api` 和 `auth-center` 的验证码都是纯内存态：生成一个码存进
  进程内 map，配置里 `Dev.SmsCode` 非空时直接放行，从来没有真的调用过短信网关
- `admin-api/pkg/payment` 里能搜到的 `SMSCode` 字段是银行卡绑卡的验证码，
  由宝付（银行侧）发送短信，这个仓库只是把用户输入的验证码转发给宝付的 API，
  跟"发短信"完全无关
- 全仓库搜了阿里云/腾讯云短信 SDK 常见的配置字段名
  （`AccessKeyId`/`SignName`/`TemplateCode`/`dysmsapi` 等），没有任何匹配

所以 v1 做的事情是：把 `photo-idphoto/api` 和 `auth-center` 里**各自重复一份**的
内存态验证码逻辑（生成、存、校验、10 分钟过期、开发态固定验证码放行）收拢到
一个服务里，并且定义好"发短信"这个动作的接口形状（`pkg/notification.Provider`），
但**没有实现任何真实网关**——`pkg/notification/mock.go` 只打日志。

这是刻意的：写一个没有真实凭证、也没法在这个沙盒里跑起来验证的短信网关签名/调用
代码（比如手写阿里云 API 的 HMAC 签名），出错了也发现不了，风险收益比很差。
等真的要接入某家短信服务商时，参照 `pkg/notification/provider.go` 的 `Provider`
接口新写一个实现（比如 `pkg/notification/aliyun/provider.go`），在
`internal/svc/servicecontext.go` 里 `mgr.Register(...)` 一行注册，`handler`
层不需要改。

## 接口

OpenAPI 契约：[`shared-libs/contracts/notification-center.openapi.yaml`](../../shared-libs/contracts/notification-center.openapi.yaml)
（从源码手工核对出来的，没有跑起来反推过）。

- `GET /health`
- `POST /internal/v1/notify/sms/code/send` `{appId, mobile}` → 生成验证码、
  存内存态、（如果 DefaultChannel 有对应 Provider）调 `Provider.SendSMS`，
  响应里带 `devHint`（跟 photo-idphoto/api 的 `/api/v1/auth/sms/send` 行为对齐）
- `POST /internal/v1/notify/sms/code/verify` `{appId, mobile, code}` → 校验，
  一次性、10 分钟过期
- `POST /internal/v1/notify/sms/send` `{appId, mobile, scene, params, channel?}` →
  非验证码场景的通用短信（比如订单通知），直接过 Provider，不落内存态

## 跟 photo-idphoto/api、auth-center 的关系

**这次没有把 `photo-idphoto/api`、`auth-center` 切过来调用这个新服务**——
道理跟 auth-center v1 README 里说的一样：改现有登录代码的调用路径属于高风险改动，
必须在能跑 `go build`/能实测登录流程的本地环境做，不适合在这个沙盒里动手。
两边现在各自的内存态验证码逻辑原样保留、没有删除。

## 本地怎么验证

```bash
cd platform-core/notification-center
go mod tidy
go build ./...
go run . -f etc/notification-center.yaml
# 另一个终端：
curl -X POST localhost:9006/internal/v1/notify/sms/code/send \
  -d '{"appId":"photo-idphoto","mobile":"13800000000"}'
curl -X POST localhost:9006/internal/v1/notify/sms/code/verify \
  -d '{"appId":"photo-idphoto","mobile":"13800000000","code":"123456"}'
```

验证通过之后，如果想真的把 `photo-idphoto/api`/`auth-center` 切过来调用这个服务
（而不是继续各自维护一份内存态逻辑），或者要接入真实短信网关，都建议单独排期，
不要和其它改动混在一起做。

## 没做的事

- 真实短信网关对接（阿里云/腾讯云等）——见上面「现状」
- 微信模板消息、APP 推送（ROADMAP 里提到的另外两项）——`Provider` 接口目前只有
  `SendSMS` 一个方法，没有为这两项占位方法，真要做时再按需扩展接口，避免定义了
  没人实现的方法造成误导
- 按 `app_id` 做发送配额和模板隔离——现在所有 App 共用同一个 Mock Provider，
  真实网关接入时如果要按 App 区分短信签名/模板，需要在 Provider 实现里加
  app_id → 签名/模板的映射配置
