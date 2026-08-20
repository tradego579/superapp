# auth-center

统一认证服务：手机号 + 短信验证码登录，签发 `shared-libs/go/pkg-auth` 格式的 JWT。

## 2026-08-12：v1 已经写出来了，还没接进现有服务

## 现状与范围

这一版做的事：把 `apps/photo-idphoto/api` 里的 `smsSend`/`smsLogin`（`internal/handler/routes.go`）
原样搬出来，跑成一个独立的 go-zero 服务。代码风格（hand-written closure + `rest.Route`，
不是 goctl 生成的 logic/types 分层）照抄 `photo-idphoto/api`，因为这个仓库两个现有
go-zero 服务都是这个写法。

没做的事，也是这一版故意留白的地方：

1. **`photo-idphoto/api` 和 `admin-api` 都还没有切过来调用这个服务**——它俩现在
   还是各自的本地登录逻辑没动过。ROADMAP 里"把签发 Token 的动作搬过去，两边改成
   调 auth-center"这一步没做。原因：这个沙盒环境没有 Go 工具链、外网也拉不到
   Go module 依赖，没法编译验证；改登录相关代码属于"一旦搬错就是登录不了"级别的
   风险，不适合在没法 `go build` 的环境里裸改现有服务。要接的话，本地起个
   有 Go 环境的机器，按下面「怎么接入」那节做。
2. **`admin-api` 的账号密码登录没有搬进来**。查过 `admin-api/internal/logic/authlogic.go`：
   它的登录跟 `SysRole`/`SysMenu`/`SysPermission`（RBAC 角色、菜单、权限）深度绑定，
   登录成功后紧接着要查角色、建菜单树、查权限列表——这些是 admin 后台自己的业务逻辑，
   不是"认证"本身该管的范围，硬塞进 auth-center 会把这个服务变成 admin 专用。
   v1 只做了两边真正共性的部分（手机号+验证码 → 发 Token），admin 的密码登录
   继续留在 `admin-api` 自己那边。
3. `photo-idphoto/api` 里 `oneClickLogin`（一键登录）和 `wxLogin`（微信登录）也没搬——
   现在两个都是占位实现（一键登录固定返回测试手机号 `17600007062`，微信登录用
   时间戳伪造一个手机号），没有接真正的三方 SDK，没有"通用逻辑"可抽。等它们接了
   真实的三方登录（个推一键登录 SDK / 微信开放平台 OAuth）之后再考虑收进来。
4. 只支持单个 App（`etc/auth-center.yaml` 里 `Auth.AppID` 是写死的一个值）。
   ROADMAP 里"新 App 注册 app_id 接入"那种动态多租户能力没做——`pkg-auth` 现在
   的 `Generate(userID, mobile)` 只会用 `JWTConfig.AppID`（配置时定死的），
   不支持按请求传 `app_id`。真要支持一个 auth-center 实例服务多个 App，
   需要扩展 `pkg-auth` 的签名（比如加一个 `GenerateForApp(userID, mobile, appID)`），
   这会影响 `photo-idphoto/api`/`admin-api` 两边已经在用的签名，必须在有 Go 工具链的
   环境里把三个模块都 `go build` 一遍才能改，这次没做。v1 的权宜之计：真要服务
   第二个 App，先跑第二个 auth-center 实例（换端口、换配置文件、`Auth.AppID` 填别的值）。
5. 没有做「Token 吊销」「Redis 黑名单」这些，`Logout` 概念都还没有——这版只有
   「发验证码」「验证码登录换 Token」两个接口。

## 跑起来

跟 `photo-idphoto/api` 一样的 go-zero 套路：

```bash
# 建库（或者改 etc/auth-center.yaml 指到已有的 jishijipu_admin 库）
createdb auth_center

cd platform-core/auth-center
go build ./...   # 这份代码没有在有 Go 工具链的环境里编译过，先跑这个确认没问题
go run . -f etc/auth-center.yaml
```

## 接口

OpenAPI 契约：[`shared-libs/contracts/auth-center.openapi.yaml`](../../shared-libs/contracts/auth-center.openapi.yaml)
（跟这份 README 一样，是从源码手工核对出来的，没有跑起来反推过）。

跟 `apps/photo-idphoto/api` 的 `/api/v1/auth/sms/send`、`/api/v1/auth/sms/login`
行为一致（因为就是原样搬过来的），路径改成了 `/internal/v1/...`（对齐
`platform-core/ai-engine` 的路径风格，暗示这是内部服务间/网关调用，不直接给前端）：

| 接口 | 说明 |
|---|---|
| `GET /health` | 健康检查 |
| `POST /internal/v1/auth/sms/send` | 入参 `{"mobile"}`，开发态固定验证码（见 `Dev.SmsCode`） |
| `POST /internal/v1/auth/sms/login` | 入参 `{"mobile","code"}`，成功返回 `{"token","expireAt","user"}` |

## 怎么接入（给以后真的要切的时候看）

1. `photo-idphoto/api` 的 `smsSend`/`smsLogin` handler 改成 HTTP 调
   `auth-center` 对应接口（或者直接把路由转发到这个服务），不再本地查/建
   `model.AppUser`、不再本地签 JWT
2. 因为 `etc/auth-center.yaml` 里的 `Auth.AccessSecret` 特意跟
   `photo-idphoto/api/etc/photo-api.yaml` 保持一致，迁移期间旧 Token
   仍然能被两边互相校验，不需要强制所有用户重新登录
3. 数据库：`photo-idphoto/api` 现在的 `app_users` 表和 auth-center 这边新建的
   `users` 表是两张独立的表，字段一样但没做数据迁移——真正切换前需要把
   `app_users` 的数据导入到 auth-center 的库（或者干脆让 auth-center 指向
   同一张表/同一个库，这样不用迁移数据，见 `etc/auth-center.yaml` 里的注释）
4. 每一步改完都要在本地实测一遍登录，确认 Token 能正常签发和校验
