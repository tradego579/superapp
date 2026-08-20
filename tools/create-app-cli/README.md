# create-app-cli

新建一个 App 的脚手架工具。把这次做 `auth-center`/`payment-center`/`storage-center`
时反复手写的 go-zero 骨架（`go.mod`+`config.go`+`servicecontext.go`+`routes.go`+
`main.go`+`etc/*.yaml`）、`app.yaml`、`go.work` 注册这几步收进一条命令。

纯 Node 脚本，不依赖 Go/网络，**这是这次开发里唯一在沙盒里真正跑起来验证过的部分**
（其余 Go 服务因为沙盒没有 Go 工具链，只做了静态检查）。

## 用法

```bash
node tools/create-app-cli/index.js <app-id> [选项]
```

- `<app-id>`：小写字母/数字/短横线，比如 `membership-card`（会直接拼进 Go module
  path `github.com/lumen/superapp-<app-id>`，所以格式比较严格）
- `--name "显示名"`：app.yaml 里的 `name`，不填就用 app-id
- `--port <number>`：api 服务端口，不填会自动扫一遍 `apps/*` 和 `platform-core/*`
  下的 `.yaml`，找一个没被占用的端口（从 9006 开始）
- `--skip-client`：只生成 `app.yaml` + api 骨架，不生成 `client-uniapp`
- `--dry-run`：只打印会生成哪些文件，不实际写盘（改脚本之后先用这个跑一遍）
- `--root <path>`：仓库根目录，默认自动推断（`tools/create-app-cli` 往上两级）

例子：

```bash
node tools/create-app-cli/index.js membership-card --name "会员卡 App"
```

会生成：

```
apps/membership-card/
├── app.yaml
├── README.md                          # 生成后的手动 checklist
├── api/
│   ├── go.mod                         # 已 replace 到 shared-libs/go
│   ├── membershipcard.go              # main
│   ├── etc/membership-card.yaml
│   └── internal/
│       ├── config/config.go           # 只有 RestConf，按需加字段
│       ├── svc/servicecontext.go
│       └── handler/routes.go          # 一个 /health 占位路由
└── client-uniapp/
    ├── package.json                   # 已声明 @superapp/uniapp-core 依赖
    ├── pages.json                     # 已配好 su-* 组件的 easycom 规则
    ├── manifest.json                  # appid 是空的，正式打包前要去申请真实的填进去
    ├── App.vue / main.js / vite.config.js / uni.scss
    └── pages/index/index.vue
```

同时会在 `go.work` 的 `use (...)` 块里追加一行 `./apps/<app-id>/api`。

## 生成之后要手动做的事

生成出来的每个 `apps/<app-id>/README.md` 里都写了，摘要：

1. `cd apps/<app-id>/api && go mod tidy && go build ./...`
2. `cd apps/<app-id>/client-uniapp && npm install && npm run dev:h5`
3. `manifest.json` 里两处空的 `appid` 需要去 DCloud/微信公众平台申请真实的
4. 目前 `auth-center` 还只支持单 App（见它的 README），新 App 想接入登录得先等
   `auth-center` 支持多 App 注册
5. 需要登录/支付/存储/AI 能力时，查 `shared-libs/go/pkg-*-sdk` 各自的 README

## 已知局限

- 生成的 go-zero 骨架没有连数据库（`config.go`/`servicecontext.go` 都是最小版本），
  要连库照抄 `apps/photo-idphoto/api` 或 `platform-core/auth-center` 的写法自己加
- `client-uniapp` 骨架是纯手写的最小版本，没有照抄 `photo-idphoto/client-uniapp`
  里 `uniReadPagesV3Plugin`/小程序直播插件等定制 vite 配置，需要的话手动抄过去
- 端口探测只扫了 `apps/`、`platform-core/` 下的 `.yaml` 文件里的 `Port:`/`api_port:`
  字段，不保证覆盖所有可能占端口的地方（比如本地跑着但没写进配置文件的临时服务）
- 没有 `--force`/覆盖已有目录的选项，重名了会直接报错退出，需要手动删目录重跑
