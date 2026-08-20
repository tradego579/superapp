# ai-engine — 智能证件照 AI 推理服务

Python 3.10 + FastAPI + ONNX Runtime (CPU)。为 2 核 CPU / 3.8GB 内存 / 无 GPU 的
Ubuntu 22.04 服务器设计：全局并发信号量 = 1，重计算串行执行。

## 启动

```bash
python3.10 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt

# 下载分割模型（约 170MB）
curl -L -o models/u2net_human_seg.onnx \
  https://github.com/danielgatis/rembg/releases/download/v0.0.0/u2net_human_seg.onnx
# 也可用轻量版 u2netp.onnx（约 4.7MB），预处理同为 320×320，文件名保持 MODEL_PATH 一致即可：
# curl -L -o models/u2net_human_seg.onnx \
#   https://github.com/danielgatis/rembg/releases/download/v0.0.0/u2netp.onnx

uvicorn app.main:app --host 127.0.0.1 --port 8001 --workers 1
```

### 环境变量

| 变量 | 默认值 | 说明 |
|---|---|---|
| `PORT` | 8001 | 监听端口 |
| `HOST` | 127.0.0.1 | 监听地址（仅本机，由 Nginx/photo-api 转发） |
| `INTERNAL_TOKEN` | dev-internal-token | 内部接口鉴权 Token |
| `MODEL_PATH` | models/u2net_human_seg.onnx | 分割模型路径 |
| `MAX_SIDE` | 480 | 默认输入长边限制 |

## 接口

- 除 `GET /internal/v1/health` 外，所有接口需请求头 `X-Internal-Token`。
- 成功统一 `{"code":0,"msg":"ok","data":{...}}`；业务失败 `{"code":400,"msg":"原因"}`；
  模型未就绪 `{"code":503,"msg":"AI模型未就绪"}`；未授权 401。
- 图片通过本地文件路径传递（与 photo-api 同机部署）。

| 接口 | 说明 |
|---|---|
| `GET /internal/v1/health` | 健康检查（免鉴权），返回模型加载状态 |
| `POST /internal/v1/quality` | 质量检测：亮度/清晰度/人脸。入参 `{"image_path"}` |
| `POST /internal/v1/compliance` | 合规检测：占比/居中/留白/双眼/完整。入参 `{"image_path"}` |
| `POST /internal/v1/idphoto` | 证件照生成：分割+换底+智能裁切+美颜+水印。入参见 `IdPhotoReq` |
| `POST /internal/v1/tools/recolor` | 换底（不裁切）。入参 `{"image_path","out_dir","background"}` |
| `POST /internal/v1/layout` | 6 寸拼版（1200×1800）。入参 `{"image_path","out_dir","count":6\|8}` |

### idphoto 入参

```json
{
  "image_path": "/abs/path/in.jpg",
  "out_dir": "/abs/path/out",
  "width": 295, "height": 413,
  "background": "blue",          // red | blue | white | #RRGGBB
  "beautify": true,
  "watermark": false,
  "hd": false,
  "cloth_path": ""               // 可选：正装模板 PNG（含透明通道）绝对路径
}
```

## 说明

- 分割模型 `u2net_human_seg.onnx` / `u2netp.onnx` 均可使用，预处理固定 320×320、
  ImageNet mean/std 归一化。
- 模型文件缺失时 idphoto / recolor 返回 503，其余接口不受影响。
- `models/*.onnx` 不入库（见 .gitignore）。

## 契约 + SDK（2026-08-12）

接口契约见 [`shared-libs/contracts/ai-engine.openapi.yaml`](../../shared-libs/contracts/ai-engine.openapi.yaml)，
Go 客户端见 [`shared-libs/go/pkg-ai-sdk`](../../shared-libs/go/pkg-ai-sdk)。两份都是照着
`app/main.py` + `app/services/*.py` 源码手工核对的，因为写这份文档的环境装不了
fastapi/uvicorn（PyPI 网络被拦截），没法起服务用 `/openapi.json` 反推校验，
本地跑起来之后建议对一遍。

**这个服务目前没有被任何东西调用**：`apps/photo-idphoto/api` 走的是
`internal/ai/` 下自己写的 Go + onnxruntime 实现，跟这个 Python 服务是两份平行的
独立实现，谁都没调谁。上面的契约 + SDK 是给以后新 App 接入准备的基础设施，
不是说现有调用代码已经切过来了。要不要把两份实现合并、怎么合并，是需要单独
评估的架构决定（进程内调用 vs 服务间 HTTP 调用的延迟/部署复杂度取舍），
见 `pkg-ai-sdk/README.md`。
