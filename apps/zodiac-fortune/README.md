# zodiac-fortune · 星座运势大全

平台第六个业务 App。参考 [华为应用市场 C10400947「星座运势大全」](https://appgallery.huawei.com/app/C10400947)：
十二星座性格/恋爱/起源、今日运势、心理测试、星座配对、星座排行、星座生肖血型解析。

## 目录

```
apps/zodiac-fortune/
├── app.yaml
├── api/                 # go-zero，默认 :9014
└── client-uniapp/       # UniApp H5 / 小程序（H5 :3050）
```

## 本地启动

```bash
cd apps/zodiac-fortune/api
go run . -f etc/zodiac-fortune.yaml
# GET http://127.0.0.1:9014/health

cd apps/zodiac-fortune/client-uniapp
npm install
npm run dev:h5
```

或：`./scripts/dev.sh`。

## 已实现的 MVP

| 能力 | 接口 / 页面 |
|---|---|
| 十二星座 | `GET /api/v1/zodiac/signs` |
| 今日运势 | `GET /api/v1/zodiac/fortune` |
| 星座配对 | `POST /api/v1/zodiac/match` |
| 星座排行 | `GET /api/v1/zodiac/rankings` |
| 心理测试 | `GET/POST /api/v1/zodiac/tests` |
| 生肖血型 | `POST /api/v1/zodiac/combo` |
| 历史 | `GET /api/v1/zodiac/records` |
| 游客标识 | 请求头 `X-Guest-Id` |

数据落 **PostgreSQL**（`jishijipu_admin`，表 `zodiac_signs` / `zodiac_rankings` / `zodiac_quizzes` / `zodiac_records`）。

后台：admin-ui 头部切到「星座运势大全」，可管星座 / 测试 / 查询记录。
