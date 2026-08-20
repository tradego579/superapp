"""FastAPI 入口：鉴权、路由、全局并发信号量。"""
import asyncio
import logging
from typing import Optional

from fastapi import FastAPI, Request
from fastapi.responses import JSONResponse
from pydantic import BaseModel

from . import config
from .services import compliance, idphoto, matting, quality, tools

logger = logging.getLogger("ai-engine")

app = FastAPI(title="ai-engine", docs_url=None, redoc_url=None)

# 全局并发信号量：重计算接口串行执行，避免并发 OOM（2C/3.8G 无 GPU）
_semaphore = asyncio.Semaphore(1)


# ---------- 通用响应 ----------

def ok(data: dict) -> JSONResponse:
    return JSONResponse({"code": 0, "msg": "ok", "data": data})


def fail(code: int, msg: str, status_code: int = 200) -> JSONResponse:
    return JSONResponse({"code": code, "msg": msg}, status_code=status_code)


def unauthorized() -> JSONResponse:
    return JSONResponse({"code": 401, "msg": "unauthorized"}, status_code=401)


def check_auth(request: Request) -> bool:
    return request.headers.get("X-Internal-Token") == config.INTERNAL_TOKEN


async def run_heavy(func, *args, **kwargs):
    """信号量 + 线程池执行重计算，业务异常转 JSON。"""
    async with _semaphore:
        try:
            result = await asyncio.get_event_loop().run_in_executor(
                None, lambda: func(*args, **kwargs))
        except RuntimeError as e:
            if "模型" in str(e) or "model" in str(e).lower():
                return fail(503, "AI模型未就绪")
            return fail(500, f"服务异常: {e}", status_code=500)
        except ValueError as e:
            return fail(400, str(e))
        except Exception as e:
            logger.exception("internal error")
            return fail(500, f"服务异常: {e}", status_code=500)
    return ok(result)


# ---------- 请求模型 ----------

class ImageReq(BaseModel):
    image_path: str


class IdPhotoReq(BaseModel):
    image_path: str
    out_dir: str
    width: int = 295
    height: int = 413
    background: str = "blue"
    beautify: bool = True
    watermark: bool = False
    hd: bool = False
    cloth_path: str = ""


class RecolorReq(BaseModel):
    image_path: str
    out_dir: str
    background: str = "blue"


class LayoutReq(BaseModel):
    image_path: str
    out_dir: str
    count: int = 6
    photo_w: int = 295
    photo_h: int = 413


# ---------- 路由 ----------

@app.get("/internal/v1/health")
def health():
    return {
        "code": 0,
        "data": {
            "status": "ok",
            "model_loaded": matting.model_loaded(),
            "model_path": config.MODEL_PATH,
            "gpu": False,
        },
    }


@app.post("/internal/v1/quality")
async def api_quality(req: ImageReq, request: Request):
    if not check_auth(request):
        return unauthorized()
    return await run_heavy(quality.check_quality, req.image_path)


@app.post("/internal/v1/compliance")
async def api_compliance(req: ImageReq, request: Request):
    if not check_auth(request):
        return unauthorized()
    return await run_heavy(compliance.check_compliance, req.image_path)


@app.post("/internal/v1/idphoto")
async def api_idphoto(req: IdPhotoReq, request: Request):
    if not check_auth(request):
        return unauthorized()
    if not matting.model_available():
        return fail(503, "AI模型未就绪")
    return await run_heavy(
        idphoto.generate_idphoto,
        image_path=req.image_path, out_dir=req.out_dir,
        width=req.width, height=req.height, background=req.background,
        beautify=req.beautify, watermark=req.watermark, hd=req.hd,
        cloth_path=req.cloth_path,
    )


@app.post("/internal/v1/tools/recolor")
async def api_recolor(req: RecolorReq, request: Request):
    if not check_auth(request):
        return unauthorized()
    if not matting.model_available():
        return fail(503, "AI模型未就绪")
    return await run_heavy(tools.recolor, req.image_path, req.out_dir, req.background)


@app.post("/internal/v1/layout")
async def api_layout(req: LayoutReq, request: Request):
    if not check_auth(request):
        return unauthorized()
    return await run_heavy(tools.layout, req.image_path, req.out_dir,
                           req.count, req.photo_w, req.photo_h)


if __name__ == "__main__":
    import uvicorn

    uvicorn.run("app.main:app", host=config.HOST, port=config.PORT, workers=1)
