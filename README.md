# superApp

多 App 共享技术平台。从"最美电子证件照"项目迁移落地，用来支撑后续新 App 快速接入共用的
认证、支付、AI、存储、后台管理能力。设计背景见 [docs/架构设计.md](./docs/架构设计.md)，
当前要做的事见 [docs/开发任务清单.md](./docs/开发任务清单.md)。

## 目录结构

```
superApp/
├── apps/                      # 业务层：每个 App 一份，各自独立可部署
│   ├── photo-idphoto/         # 证件照 App（从原 photo 项目迁移）
│   │   ├── client-uniapp/     # C 端 UniApp
│   │   ├── api/               # 业务 API（go-zero）
│   │   └── app.yaml           # 这个 App 的注册信息 + 依赖声明
│   ├── incense-wish/          # 上柱香许愿助手（第二 App，参考华为市场 C108523273）
│   │   ├── client-uniapp/     # C 端 UniApp（H5 :3010）
│   │   ├── api/               # 业务 API（go-zero :9010）
│   │   └── app.yaml
│   ├── health-recorder/       # 健康记录仪（第三 App，参考华为市场 C116809315）
│   │   ├── client-uniapp/     # C 端 UniApp（H5 :3020）
│   │   ├── api/               # 业务 API（go-zero :9011）
│   │   └── app.yaml
│   ├── spin-decide/           # 大转盘小决定（第四 App，参考华为市场 C101957955）
│   │   ├── client-uniapp/     # C 端 UniApp（H5 :3030）
│   │   ├── api/               # 业务 API（go-zero :9012）
│   │   └── app.yaml
│   ├── gibberish-gen/         # 胡言乱语生成器（第五 App，参考华为市场 C105176639）
│   │   ├── client-uniapp/     # C 端 UniApp（H5 :3040）
│   │   ├── api/               # 业务 API（go-zero :9013）
│   │   └── app.yaml
│   └── zodiac-fortune/        # 星座运势大全（第六 App，参考华为市场 C10400947）
│       ├── client-uniapp/     # C 端 UniApp（H5 :3050）
│       ├── api/               # 业务 API（go-zero :9014）
│       └── app.yaml
│
├── platform-core/             # 平台层：所有 App 共用的中台服务
│   ├── auth-center/           # v2：多 app_id 签发 + 经 notification-center 发短信，health-recorder 已接入，见目录内 README
│   ├── payment-center/        # v2：支付库单源化（shared-libs/go/pkg-payment）+ DB 渠道配置；admin-api 可用 CenterURL 一键切换/回滚，见目录内 README
│   ├── ai-engine/             # 已可用：Python AI 推理服务（抠图/证件照/人脸检测），契约见 shared-libs/contracts
│   ├── storage-center/        # v1 已写出来（MinIO/S3 兼容），没有服务在用，见目录内 README
│   ├── notification-center/   # v2 已接阿里云短信（mock + aliyun 双 Provider），photo-api 验证码登录已接入，见目录内 README
│   └── admin-console/         # 统一后台（admin-ui + admin-api，从原 admin/ 迁移）
│
├── shared-libs/                # 库层：被 import，不单独部署
│   ├── go/
│   │   ├── go.mod              # shared-go-libs 模块（github.com/lumen/superapp-shared-go）
│   │   ├── pkg-auth/            # 已落地：合并自两份重复的 jwt.go
│   │   ├── pkg-common/          # 已落地：合并自两份重复的响应结构
│   │   ├── pkg-payment/         # 支付库单源（宝付/支付宝签名验签），admin-api 与 payment-center 共用
│   │   ├── pkg-payment-sdk/     # 调 payment-center 的客户端；admin-api remote 模式在用
│   │   ├── pkg-storage-sdk/     # 已写出来，调 storage-center 的客户端；目前没有服务在用（见目录内 README）
│   │   ├── pkg-notification-sdk/# 调 notification-center 的客户端；photo-api/auth-center 在用
│   │   └── pkg-ai-sdk/          # 已写出来，调 ai-engine 的客户端；目前没有服务在用（见目录内 README）
│   ├── frontend/
│   │   ├── uniapp-core/         # 已按方案 B 落地，待本地跑 npm run dev:h5 验证，见目录内 README
│   │   ├── admin-ui-core/       # 待建
│   │   └── design-tokens/       # 待建
│   └── contracts/               # ai-engine/auth-center/payment-center/storage-center/
│                                 # notification-center 的 openapi.yaml 都已写，从源码手工核对出来的
│
├── infra/                      # 基础设施（nginx、部署脚本，从原 deploy/ 迁移）
├── tools/create-app-cli/       # 已落地：一条命令生成新 App 骨架，唯一在沙盒里跑通验证过的部分
├── go.work                     # 本地开发工作区，串联 shared-go-libs 和各 go-zero 服务
└── docs/
    ├── 架构设计.md               # 设计方案全文
    └── 开发任务清单.md            # 落地进度 + 下一步任务
```

## 已经做完的事

- `photo-idphoto`（原 photo 项目）、`admin-console`（原 admin 项目）、`ai-engine`、部署脚本，
  已完整迁移到对应目录，代码和依赖都在
- `photo-idphoto/api` 和 `admin-console/admin-api` 里原本重复的两份 `pkg/auth/jwt.go`，
  已合并成 `shared-libs/go/pkg-auth`，两边的 `go.mod` 已经用 `replace` 指向本地共享包，
  import 路径也已经改好（业务逻辑代码没有改动）
- 两边重复的 `common/types` 响应结构同理合并成了 `shared-libs/go/pkg-common`
- `go.work` 已配置好，本地开发时两个 go-zero 服务能直接解析到 `shared-go-libs`
- **2026-08-12 这一轮新增**（P1/P2/P3，详细清单和每一项的风险说明见
  [docs/开发任务清单.md](./docs/开发任务清单.md)，**全部都还没有编译/构建验证过**）：
  - `uniapp-core` 已按方案 B 落地：`sheep/` 下 70+ 个通用文件搬进了共享包，
    `client-uniapp` 接了 `file:` 依赖
  - `auth-center`：新建独立服务，手机号+验证码登录（`photo-idphoto/api`/
    `admin-api` 都还没切过来调用）
  - `ai-engine` 契约化：`shared-libs/contracts/ai-engine.openapi.yaml` +
    `pkg-ai-sdk`（发现 `photo-idphoto/api` 其实没在调这个 Python 服务，见
    `pkg-ai-sdk/README.md`）
  - `payment-center`：`admin-api/pkg/payment`（含宝付协议支付签名逻辑）逐字节
    复制成独立服务 + `pkg-payment-sdk`，`admin-api` 完全没改动。**这项涉及真实
    银行卡代扣，动它之前务必先读 `platform-core/payment-center/README.md`**
  - `storage-center`：新建 MinIO/S3 兼容对象存储网关 + `pkg-storage-sdk`
  - `notification-center`：调研确认全仓库没有任何真实短信/推送发送代码
    （`photo-idphoto/api`/`auth-center` 都是纯内存态验证码），新建独立服务收拢
    这部分重复逻辑，定义了 `Provider` 抽象但只实现 `MockProvider`——没有写
    没法验证的真实网关签名代码。产出了 `pkg-notification-sdk`
  - `shared-libs/contracts/`：补齐了 auth-center/payment-center/storage-center/
    notification-center 四份 OpenAPI 契约（跟 ai-engine 那份一样，从源码手工
    核对，不是跑起来反推的）；payment-center 那份额外标注了一个真实的代码细节——
    响应体字段是 PascalCase 不是 snake_case，因为 `pkg/payment` 的 Resp struct
    没写 JSON tag（继承自 admin-api 的既有代码，不是契约笔误）
  - P3 多租户：核心表加了 `app_id` 列，RBAC 加了"可管理的 App 范围"
    （`SysRoleApp`）；admin-ui 头部可切换「最美电子证件照 / 上柱香许愿助手」，
    请求带 `X-App-Id`，上柱香运营页（祈愿/香火/会话）已接上
  - `tools/create-app-cli`：一条命令生成新 App 的完整骨架（`app.yaml` +
    go-zero API 骨架 + `client-uniapp` 骨架 + 自动注册进 `go.work`）。**这是
    本轮唯一在沙盒里真正跑通验证过的产出**——纯 Node、不依赖 Go/网络，实测了
    正常生成、报错路径、端口自动探测；生成出的 Go/uni-app 骨架本身还是要在本地
    `go build`/`npm run dev:h5` 验证

## 本地一键启动

```bash
# 先检查 Go / Node / pnpm / PG:5432 / Redis:6379
./scripts/dev.sh doctor

# 启动核心链路（admin-api + photo-api + admin-ui + uniapp H5）
./scripts/dev.sh

# 可选：带上 Python ai-engine，或连同未接入的平台中心一起起
./scripts/dev.sh start ai
./scripts/dev.sh start all

# PG/Redis 没起时，可让脚本用 docker 拉（库账号对齐本地 yaml）
WITH_DOCKER_INFRA=1 ./scripts/dev.sh

./scripts/dev.sh status
./scripts/dev.sh stop
```

| 服务 | 端口 | 默认是否启动 |
|---|---|---|
| admin-api | 9001 | 是 |
| photo-api | 9002 | 是 |
| admin-ui | 5174 | 是 |
| photo-idphoto H5 | 3001 | 是 |
| incense-wish api / H5 | 9010 / 3010 | 是（第二 App） |
| health-recorder api / H5 | 9011 / 3020 | 是（第三 App） |
| spin-decide api / H5 | 9012 / 3030 | 是（第四 App） |
| gibberish-gen api / H5 | 9013 / 3040 | 是（第五 App） |
| zodiac-fortune api / H5 | 9014 / 3050 | 是（第六 App） |
| ai-engine | 8001 | `ai` / `all` |
| auth-center / payment / storage / notification | 9003–9006 | `platform` / `all`（业务侧尚未接入） |

日志与 PID 在 `.dev/logs`、`.dev/run`。C 端开发登录：任意手机号 + 验证码 `123456`。
后台：http://127.0.0.1:5174/ ，账号 `admin` / `123456`，头部可切换多个 App。

## 生产部署

目标机 Ubuntu，免密 SSH + 一键发布见 [docs/部署.md](./docs/部署.md)。

```bash
cp infra/deploy.env.example infra/deploy.env   # 填主机 / 密钥 / 库密码
./scripts/setup-ssh.sh                         # 首次装公钥
./scripts/deploy.sh                            # 编译、上传、启动
```

门户 `http://<主机>/`，后台 `http://<主机>/admin/`，下载页 `http://<主机>/download/`。
独立域名与 UniApp APK 见 [docs/部署.md](./docs/部署.md)。

## 还没做、需要人工在本地验证的事

因为这里是脚手架搭建阶段（没有 Go/完整 uni-app 构建环境做端到端验证），上面这些改动
**逻辑上应该没问题（关键改动都做了静态核对），但需要你在本地跑一遍 `go build ./...`
（每个 go.work 里列出的模块都跑一遍）、`npm run dev:h5`、以及对测试库跑一次 GORM
AutoMigrate 确认没问题**。

完整的任务顺序、验收标准、每一项具体要在本地做什么验证，见
[docs/开发任务清单.md](./docs/开发任务清单.md)。
