# health-recorder · 健康记录仪

平台第三个业务 App。参考 [华为应用市场 C116809315「健康记录仪-AI心率检测」](https://appgallery.huawei.com/app/C116809315)：
扫脸评估心率、血压、血糖趋势、呼吸、HRV、心理压力、BMI、皮肤年龄。

**评估结果仅供日常参考，不能替代医疗诊断。**

## 目录

```
apps/health-recorder/
├── app.yaml
├── api/                 # go-zero，默认 :9011
└── client-uniapp/       # UniApp H5 / 小程序
```

## 本地启动

```bash
cd apps/health-recorder/api
go run . -f etc/health-recorder.yaml
# GET http://127.0.0.1:9011/health

cd apps/health-recorder/client-uniapp
npm install
npm run dev:h5
```

或：`./scripts/dev.sh`（会一起起 admin / 证件照 / 上柱香 / 健康记录仪）。

## 已实现的 MVP

| 能力 | 接口 / 页面 |
|---|---|
| 指标目录 | `GET /api/v1/health/metrics` |
| 开始测一测 | `POST /api/v1/health/scan` + 进度轮询 |
| 评估报告 | `GET /api/v1/health/scan/:id` |
| 历史记录 | `GET /api/v1/health/records` |
| 游客标识 | 请求头 `X-Guest-Id` |

数据落 **PostgreSQL**（`jishijipu_admin`，表 `health_metric_types` / `health_scans`）。
测一测为演示评估（约 8 秒），不接真实医疗算法。

后台：admin-ui 头部切到「健康记录仪」，可看检测记录 / 指标项。
