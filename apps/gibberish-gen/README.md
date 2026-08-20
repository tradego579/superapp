# gibberish-gen · 胡言乱语生成器

平台第五个业务 App。参考 [华为应用市场 C105176639「胡言乱语生成器」](https://appgallery.huawei.com/app/C105176639)：
聊天文案、废话文学、黑化、舔狗语录、问天答地、绝绝子，以及安慰/道歉/怼人表情包，外加申论、互联网黑话、检讨书长文。

## 目录

```
apps/gibberish-gen/
├── app.yaml
├── api/                 # go-zero，默认 :9013
└── client-uniapp/       # UniApp H5 / 小程序（H5 :3040）
```

## 本地启动

```bash
cd apps/gibberish-gen/api
go run . -f etc/gibberish-gen.yaml
# GET http://127.0.0.1:9013/health

cd apps/gibberish-gen/client-uniapp
npm install
npm run dev:h5
```

或：`./scripts/dev.sh`。

## 已实现的 MVP

| 能力 | 接口 / 页面 |
|---|---|
| 分类 | `GET /api/v1/gibberish/categories` |
| 生成 | `POST /api/v1/gibberish/generate` |
| 历史 | `GET /api/v1/gibberish/records` |
| 游客标识 | 请求头 `X-Guest-Id` |

数据落 **PostgreSQL**（`jishijipu_admin`，表 `gibberish_categories` / `gibberish_templates` / `gibberish_records`）。

后台：admin-ui 头部切到「胡言乱语生成器」，可管分类 / 模板 / 生成记录。
