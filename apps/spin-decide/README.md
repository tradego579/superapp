# spin-decide · 大转盘小决定

平台第四个业务 App。参考 [华为应用市场 C101957955「大转盘小决定」](https://appgallery.huawei.com/app/C101957955)：
用转盘轻松做决定，附带掷骰子、抛硬币、随机数、不要点炸弹、指尖轮盘。

## 目录

```
apps/spin-decide/
├── app.yaml
├── api/                 # go-zero，默认 :9012
└── client-uniapp/       # UniApp H5 / 小程序（H5 :3030）
```

## 本地启动

```bash
cd apps/spin-decide/api
go run . -f etc/spin-decide.yaml
# GET http://127.0.0.1:9012/health

cd apps/spin-decide/client-uniapp
npm install
npm run dev:h5
```

或：`./scripts/dev.sh`（会一起起 admin / 证件照 / 上柱香 / 健康记录仪 / 大转盘）。

## 已实现的 MVP

| 能力 | 接口 / 页面 |
|---|---|
| 转盘列表 | `GET /api/v1/spin/wheels` |
| 自定义转盘 | `POST /api/v1/spin/wheels` |
| 转动 / 工具 | `POST /api/v1/spin/play` |
| 历史记录 | `GET /api/v1/spin/records` |
| 游客标识 | 请求头 `X-Guest-Id` |

内置转盘：今晚吃什么、真心话大冒险、谁来做家务、周末去哪。
工具：`dice` / `coin` / `number` / `bomb` / `finger`。

数据落 **PostgreSQL**（`jishijipu_admin`，表 `spin_wheels` / `spin_records`）。

后台：admin-ui 头部切到「大转盘小决定」，可管转盘模板 / 决定记录。
