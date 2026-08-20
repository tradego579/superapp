# UniApp API 环境切换

`sheep/config/index.js` 按 `NODE_ENV` 选择：

| 模式 | 使用变量 | 典型命令 | 当前正式值 |
|------|----------|----------|------------|
| development | `SHOPRO_DEV_BASE_URL` | `npm run dev:h5` / HBuilderX「运行」 | `http://localhost:8080` |
| production | `SHOPRO_BASE_URL` | `npm run build:h5` / HBuilderX「发行」 | `http://114.215.180.117:19780` |

- 基址只写主机+端口，**不含** `/shop/api`。
- path 前缀：相对路径（无前导 `/`）由 `SHOPRO_API_PATH=/shop/api/` 拼接；以 `/` 开头的（如 `/user/api/...`、`/file/api/upload`）直接挂在基址后。
- 对外 HTTP 端口 **19780**（nginx）；**19779 是 SSH，不可作 API**。

## 改服务器地址

编辑 `.env.production`（生产构建）或 `.env` / `.env.development`（本地开发）：

```ini
SHOPRO_BASE_URL = http://114.215.180.117:19780
SHOPRO_DEV_BASE_URL = http://localhost:8080
```

与部署主机对齐时，参考仓库根目录 `deploy.env` 的 `DEPLOY_HOST` / `PUBLIC_HTTP_PORT`（勿把 `DEPLOY_SSH_PASSWORD` 写进 uniapp）。

## 本地仍连本机

```ini
SHOPRO_DEV_BASE_URL = http://localhost:8080
```

临时用本机 H5 打服务器 API：把 `SHOPRO_DEV_BASE_URL` 改成 `http://114.215.180.117:19780` 后重启 `dev:h5`。

## 构建命令

```bash
cd shopro-uniapp
npm install
npm run build:h5          # 产物 dist/build/h5，API = SHOPRO_BASE_URL
# 或由仓库 scripts/deploy.sh 的 h5 组件一并构建上传
```

开发：

```bash
npm run dev:h5            # http://localhost:3001，API = SHOPRO_DEV_BASE_URL
```

## 安卓正式包（务必选「发行 / 生产」）

HBuilderX 与 CLI 行为一致：**「运行」= development（易指向 localhost）**；**「发行」= production（写入 `SHOPRO_BASE_URL`）**。

1. 确认 `.env.production` 中 `SHOPRO_BASE_URL = http://114.215.180.117:19780`。
2. HBuilderX：打开本项目 → **发行 → 原生 App-云打包**（或本地打包）→ 选 Android；**不要**用「运行到手机」当正式包。
3. CLI（若已装 `@dcloudio/uvm` / uni CLI）：对 app 平台执行 **production** 构建后再打包，勿用 `dev` / `UNI_NODE_ENV=development`。
4. 改完 env 必须重新发行；真机上若仍连不上，检查明文 HTTP（`manifest` 中 `usesCleartextTraffic`）与设备网络能否访问 `114.215.180.117:19780`。

App / 小程序同样走上述 env；改完需重新运行或重新打包。

## CORS（H5 跨域）

H5 页面源与 Gateway 不同源时，需在 Gateway `CORS.AllowedOrigins` 放行页面 Origin。模板见 `jishijipu-platform/gateway/etc/gateway.yaml`。当前含 `"*"` 时任意 Origin 可通过；收紧白名单时务必保留本地与正式 H5 Origin。
