# photo-api（C 端）

端口默认 `9002`。与 admin 共用 PostgreSQL，启动时自动建表并种子规格/套餐/银行/协议。

```bash
cd photo-api
go mod tidy
make run
# GET http://127.0.0.1:9002/health
```

开发登录：任意手机号 + 验证码 `123456`（见 `etc/photo-api.yaml` → `Dev.SmsCode`）。

## AI 图像处理（内置，非独立服务）

- 抠图：`github.com/yalue/onnxruntime_go` + u2net 人像分割 ONNX 模型（CGO 加载 onnxruntime 动态库）。
- 人脸检测：`github.com/esimov/pigo`，级联文件 `assets/facefinder`（已提交）。
- 图像操作：`github.com/disintegration/imaging` + 标准库 + `golang.org/x/image`。

### 运行时依赖（不提交 git，见根 .gitignore）

| 文件 | 来源 |
| --- | --- |
| `models/u2net_human_seg.onnx` | https://github.com/danielgatis/rembg/releases/download/v0.0.0/u2net_human_seg.onnx （约 176MB） |
| `lib/libonnxruntime.dylib`（macOS）/ `libonnxruntime.so`（Linux） | https://github.com/microsoft/onnxruntime/releases v1.17.1 |
| `assets/facefinder` | https://github.com/esimov/pigo/raw/master/cascade/facefinder （已提交） |

模型或动态库缺失时服务优雅降级：抠图类接口（`/api/v1/photo/generate`、`/api/v1/tools/recolor`）返回 `code=503`，其余功能不受影响。

### 生产构建注意

`onnxruntime_go` 依赖 CGO。交叉编译 Linux 产物时需 `CGO_ENABLED=1` 并配置对应 CC（由部署脚本处理）。

## 新增接口一览

- `POST /api/v1/upload`（JWT）multipart 直传（jpeg/png/webp，≤10MB）→ `{key, url}`
- `GET /uploads/:file` 本地静态服务（生产由 nginx 托管）
- `POST /api/v1/photo/generate`（JWT）证件照生成（抠图/换底/裁切/美颜/水印/高清/换装）
- `POST /api/v1/photo/quality-check`（JWT）亮度/清晰度/人脸数质量检测
- `POST /api/v1/photo/compliance`（JWT）合规启发式检查（占比/居中/留白/贴边）
- `GET  /api/v1/photo/tasks/:id`（JWT）任务状态查询
- `POST /api/v1/tools/recolor`（JWT）换底色
- `POST /api/v1/tools/compress-kb`（JWT）压缩到指定 KB
- `POST /api/v1/tools/resize-px`（JWT）修改像素尺寸
- `GET  /api/v1/version/check`（公开）版本检查
