# incense-wish · 上柱香许愿助手

平台第二个业务 App。参考 [华为应用市场 C108523273「上柱香许愿助手」](https://appgallery.huawei.com/app/C108523273)：
模拟上香/烧烛、祈福许愿、静心专注。

## 目录

```
apps/incense-wish/
├── app.yaml
├── api/                 # go-zero，默认 :9010
└── client-uniapp/       # UniApp H5 / 小程序
```

## 本地启动

```bash
# API
cd apps/incense-wish/api
go run . -f etc/incense-wish.yaml
# GET http://127.0.0.1:9010/health

# H5（另开终端）
cd apps/incense-wish/client-uniapp
npm install
npm run dev:h5
```

或：`./scripts/dev.sh`（会一起起 admin / 证件照 / 上柱香）。

## 已实现的 MVP

| 能力 | 接口 / 页面 |
|---|---|
| 香火品类 | `GET /api/v1/incense/types` · 首页横向选择 |
| 点燃上香 | `POST /api/v1/incense/light` + session 进度轮询 |
| 写下心愿 | `POST /api/v1/wish` · `pages/wish/create` |
| 祈愿记录 | `GET /api/v1/wish/list` · `pages/wish/list` |
| 游客标识 | 请求头 `X-Guest-Id`（本地 storage 生成） |

数据落 **PostgreSQL**（`jishijipu_admin`，表 `incense_types` / `incense_wishes` /
`incense_burn_sessions`，带 `app_id`）。DSN 配在 `api/etc/incense-wish.yaml`。
未配 DSN 时用内存（重启清空）。登录/支付/桌面小组件未做。

后台：admin-ui 头部切到「上柱香许愿助手」，可看祈愿/香火/会话。

## 下一步

1. auth-center 支持多 `app_id` 后，把游客态换成正式登录
2. 桌面小组件、音效、更真实的香火动效
