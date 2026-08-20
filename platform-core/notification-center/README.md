# notification-center

短信统一收发服务。v1（2026-08-12）只有 MockProvider；**v2（2026-08-20）已接入
阿里云短信真实通道，并迎来第一个调用方 `photo-idphoto/api`**（生产短信验证码
登录经此服务送达）。本地已 `go build` / `go test` 通过。

## 现状：mock + 阿里云两个 Provider

- `mock`：永远注册，只打日志不真实发送，供本地联调（`DefaultChannel: mock`）
- `aliyun`：`Notification.Aliyun` 四件套（AccessKeyId/AccessKeySecret/SignName/
  TemplateCode）**全部配齐**才会注册，签名/请求构造全部交给官方 SDK
  `alibaba-cloud-sdk-go/services/dysmsapi`，不手写 HMAC 签名

防呆设计：

- 四件套只配了一部分 → 当作没配，启动打 WARN，不注册
- `DefaultChannel: aliyun` 但密钥没配齐 → 启动打 WARN，发送时明确报错
- `/sms/code/send` 在非开发模式下**拒绝走 mock 通道**（返回 503"短信通道未配置"），
  避免"显示发送成功但用户收不到短信"的静默故障
- 真实通道模式下：生成随机 6 位码（`crypto/rand`）→ 发送成功后才落内存态，
  发送失败用户侧明确收到 502

## 接入阿里云短信

1. 阿里云控制台 → 短信服务 → 申请签名 + 验证码模板（模板变量用 `${code}`）
2. 本地：把四件套填进 `etc/notification-center.yaml`，`DefaultChannel: aliyun`
3. 生产：只需在 `infra/deploy.env` 填 `ALIYUN_SMS_AK/SK/SIGN/TEMPLATE`，
   `scripts/deploy.sh` 会渲染生产 yaml；**没配齐时部署脚本会有意让 photo-api
   保持 503「短信通道未配置」，而不是落 mock 假发送**
4. 发送结果以阿里云响应体 `Code == "OK"` 为准（业务错误 HTTP 也是 200，
   比如签名未审核/触发流控）

历史背景（v1 为什么只有 mock）：2026-08-12 调研确认全仓库没有任何真实短信发送
代码（`photo-idphoto/api`/`auth-center` 都是纯内存态验证码，`admin-api` 里的
`SMSCode` 是宝付绑卡验证码转发，与发短信无关），且沙盒无 Go 工具链无法验证
签名代码，所以只定义了 `Provider` 抽象。该限制在 v2 已解除。

## 接口

OpenAPI 契约：[`shared-libs/contracts/notification-center.openapi.yaml`](../../shared-libs/contracts/notification-center.openapi.yaml)
（从源码手工核对出来的，没有跑起来反推过）。

- `GET /health`
- `POST /internal/v1/notify/sms/code/send` `{appId, mobile}` → 生成验证码、
  存内存态、调 `Provider.SendSMS`。开发模式（`Dev.SmsCode` 非空）响应带
  `devHint`；真实通道模式发送成功才落码，失败返回 502
- `POST /internal/v1/notify/sms/code/verify` `{appId, mobile, code}` → 校验，
  一次性、10 分钟过期
- `POST /internal/v1/notify/sms/send` `{appId, mobile, scene, params, channel?}` →
  非验证码场景的通用短信（比如订单通知），直接过 Provider，不落内存态

## 跟 photo-idphoto/api、auth-center 的关系

**`photo-idphoto/api` 已接入（2026-08-20）**：它的 `/api/v1/auth/sms/send` 在
生产模式（`Dev.SmsCode` 为空）下生成随机验证码、本地存内存态（校验逻辑不变），
只把"送达"这一步经 `pkg-notification-sdk` 的 `SendSMS` 打到本服务。这样划分的
原因：改登录校验路径风险高，只改"发送"动作影响面最小；`Notify.BaseURL` 未配置时
保持原有的 503 行为。

`auth-center` 仍未接入（它本身也还没有调用方），后续接入时同样建议只切"发送"。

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

想本地实测真实发送链路：清空 `Dev.SmsCode`、填好 Aliyun 四件套、
`DefaultChannel: aliyun`，再跑上面第一条 curl，应真实收到短信（注意阿里云
签名/模板要先过审，且测试手机号可能在阿里云控制台有日限额）。

`photo-idphoto/api` 的接入已完成（见上节）；`auth-center` 真要切过来时同样建议
只切"发送"、单独排期，不要和其它改动混在一起做。

## 没做的事

- 除 verify_code 外的场景模板（订单通知等）——`AliyunProvider` 目前只配了
  verify_code 一个模板，真要接时把 TemplateCode 升级成 scene → 模板映射
- 微信模板消息、APP 推送（ROADMAP 里提到的另外两项）——`Provider` 接口目前只有
  `SendSMS` 一个方法，没有为这两项占位方法，真要做时再按需扩展接口，避免定义了
  没人实现的方法造成误导
- 按 `app_id` 做发送配额和模板隔离——现在所有 App 共用同一个 Mock Provider，
  真实网关接入时如果要按 App 区分短信签名/模板，需要在 Provider 实现里加
  app_id → 签名/模板的映射配置
