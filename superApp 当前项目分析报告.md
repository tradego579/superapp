# superApp 当前项目分析报告

**原报告日期：** 2026-08-13（静态扫描，未连生产）  
**复核日期：** 2026-08-14（GMT+8）  
**分析对象：** `/Users/lumen/Desktop/superApp` + 现网 `https://www.dogxfast.com`  
**本次动作：** 已部署第一阶段现网止血。短信 123456 / `devHint`、一键登录、微信伪造登录、MockPay、后台默认口令均已在生产关闭；订单已迁到 `photo` 库。

## 一、对照结论

原报告把项目定性为「可内测、不宜公网」。这个判断在 8 月 13 日白天成立，**当晚之后已经过时**：门户、后台、证件照 H5、支付宝手机网站支付均已挂在 `www.dogxfast.com`（HTTPS）。

| 原报告判断 | 复核后 | 说明 |
|---|---|---|
| 不建议面向公网正式发布 | **已经在公网运行** | HTTPS + Let’s Encrypt，证件照 H5 走支付宝正式网关 |
| 支付只是平台雏形 / payment-center 未接入 | **部分过时** | 生产收款走 `admin-api` 的支付宝 Provider，不是 `payment-center` |
| 未连接真实支付渠道 | **已过时** | 已用正式 APPID 下单；验签缺 `sign_type` 已修 |
| 12 个 Go 模块、约 17,427 行 | **需更新数字** | 现约 **19,613** 行 / 142 个 `.go`；admin-api **8,620**，photo-api **3,241** |
| Go 测试仅 2 个源文件 | **需更新** | 现 4 个：admin-api / payment-center 各有 baofu + alipay |
| 前端测试 27/29 | **管理端 8/8 已绿** | `login-orb` / `max-height: 700px` 断言已跟上登录页 |
| 平台中心可复用 | **方向对、运行时未用** | auth/payment/storage/notification 仍未进生产进程；证件照支付直连 admin-api |

> **总体判断：** 现网 P0 登录绕过已关闭。证件照短信登录在接入真实短信通道前会返回「短信通道未配置」。后台用 `infra/deploy.env` 里的 `ADMIN_BOOTSTRAP_PASSWORD`。

| 维度 | 原评 | 复核 | 说明 |
|---|---|---|---|
| 产品与架构方向 | 良好 | 良好，但有漂移 | 目标是平台中心；现网支付实际长在 admin-api |
| 可构建性 | 良好 | 良好 | 仍可本地/远端编译；H5 已按 HTTPS origin 发布 |
| 自动化测试 | 偏弱 | 仍偏弱 | 支付多了签名单测；核心登录/回调/开通 VIP 仍无 API 测试 |
| 安全发布准备度 | 较低 | **现网 P0 已关** | 123456 / 一键登录 / MockPay 已拒绝；缺真实短信通道 |
| 运维与交付治理 | 中低 | 中低 | 仍无仓库级 CI；无 git 元数据；锁文件仍只有 3 份 |

## 二、现网与架构

生产入口：`https://www.dogxfast.com/` ，后台 `/admin/`，证件照 H5 `/a/photo/`。

**收款链路**

```
证件照 H5 选套餐
  → photo-api 创建订单（库：photo，带 app_id=photo-idphoto）
  → photo-api 调 127.0.0.1:9001 /internal/v1/pay/create（loopback，流水带同一 app_id）
  → admin-api 支付宝 wap.pay，密钥在 pay_channels 表
  → 用户付完 notify → 只在 PhotoDB 标订单 + 开通 VIP
```

`payment-center` 生产未部署。H5 走支付宝；宝付 mock 开通仅在 `Dev.MockPay=true` 时生效。

**订单：** C 端与后台 PhotoDB 统一为 `photo` 库；支付流水在 `jishijipu_admin`。旧数据用 `scripts/migrate-photo-biz-to-photo-db.sh` 迁到 `photo`。

## 三、原报告仍成立（非本次范围）

- 仓库 yaml / `dist/etc` 仍是明文 DSN 结构（口令走 deploy.env，支付宝私钥在 DB）
- 服务间认证仍主要靠 loopback，不是服务 JWT
- AutoMigrate、缺 CI、锁文件不全、CORS `*`、测试偏弱

## 四、本次已改的 P0 / P1

| 项 | 仓库改动 | 现网 |
|---|---|---|
| 发送验证码回显 `devHint` | 仅 `Dev.SmsCode` 非空才回显；生产空配置直接 503 | 已验证：无明文验证码 |
| 空配置回退 `123456` | 已删除；auth/notification-center 同步 | 已验证：123456 登录失败 |
| 一键登录 / 微信登录占位 | 未接 SDK 时直接拒绝 | 已验证：返回未开通 |
| 生产 `SmsCode` / `MockPay` | 生产 yaml 空码、`MockPay: false` | 已发布 |
| 后台 `admin` / `123456` | 拒绝默认口令并轮换 | 已验证：123456 为 403；bootstrap 可登录 |
| 订单双库 | photo-api 指向 `photo`；迁移脚本按共有列 COPY | 用户 2、订单 4 已在 `photo` |

本地联调：`photo-api.yaml` 仍可保留 `SmsCode: "123456"`；`admin-api.yaml` 为 `AllowDefaultPassword: true`。

## 五、改造路线图

### 第一阶段：现网止血（已完成 2026-08-14）

现网验收：任意手机号 + 123456 不能登录；发送接口无验证码；`admin/123456` 进不了后台；订单在 `photo` 库。

**副作用：** 尚未接入短信网关，证件照短信登录会提示「短信通道未配置」。下一步应接真实短信通道。

### 第二阶段：配置与支付边界（2–3 天）

生产 yaml 只从 env 渲染；支付宝签名/回调补 API 测试。

### 第三阶段：质量门禁与平台收敛（1–2 周）

CI、锁文件、去掉 AutoMigrate、服务 JWT。**在业务真正切过去之前，不要把 payment-center 当生产支付系统宣传。**

## 六、最终结论

原报告错在时点：项目已经公网运行。第一阶段现网止血已落地：固定验证码、一键/微信占位登录、MockPay、后台默认口令均已关闭。下一优先项是接入真实短信通道，否则证件照无法用验证码登录。

## 七、核查依据

| 类别 | 位置 |
|---|---|
| 现网 | `https://www.dogxfast.com` |
| 支付 | `admin-api/pkg/payment/alipay`、`photo-api` `alipay.go` |
| 短信 | `photo-api` `smsSend` / `VerifySmsCode`；生产 yaml 不写 `SmsCode` |
| 后台口令 | `EnsureAdminPassword`、`Auth.AllowDefaultPassword` |
| 订单 | `app_orders.app_id`、PhotoDB=`photo` |
| 规模 | Go 约 19,613 行 |

> 支付宝密钥、数据库口令、后台新口令不写入本报告。
