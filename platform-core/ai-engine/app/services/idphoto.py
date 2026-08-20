"""证件照生成主流程：分割 -> 换装(可选) -> 换底 -> 智能裁切 -> 美颜 -> 水印 -> 保存。"""
import os
import time
import uuid

import cv2
import numpy as np

from ..utils import image_io
from . import matting, quality, tools

COMPOSITE_MAX_SIDE = 1280

WATERMARK_TEXT = "智能证件照 预览"

_FONT_CANDIDATES = [
    "/System/Library/Fonts/PingFang.ttc",                     # macOS
    "/System/Library/Fonts/STHeiti Light.ttc",                # macOS
    "/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc",           # Ubuntu 文泉驿
    "/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc", # Ubuntu Noto
    "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
]


def _detect_face(img_bgr: np.ndarray):
    gray = cv2.cvtColor(img_bgr, cv2.COLOR_BGR2GRAY)
    faces = quality.detect_faces(gray)
    return faces[0] if faces else None


def _apply_cloth(img_bgr: np.ndarray, face, cloth_path: str) -> np.ndarray:
    """简化换装：按人脸框估计肩颈位置，将正装模板合成到人物上。"""
    if not cloth_path or not os.path.isfile(cloth_path):
        return img_bgr
    cloth = cv2.imread(cloth_path, cv2.IMREAD_UNCHANGED)
    if cloth is None or cloth.ndim != 3 or cloth.shape[2] != 4:
        return img_bgr
    if face is None:
        return img_bgr

    fx, fy, fw, fh = face
    ih, iw = img_bgr.shape[:2]

    # 肩宽 ≈ 1.9 倍脸宽；顶边放在脸底 + 5% 脸高
    target_w = int(fw * 1.9)
    scale = target_w / cloth.shape[1]
    target_h = max(1, int(cloth.shape[0] * scale))
    cloth = cv2.resize(cloth, (target_w, target_h), interpolation=cv2.INTER_AREA)

    top = int(fy + fh + 0.05 * fh)
    left = int(fx + fw / 2 - target_w / 2)

    # 计算与画布的重叠区域
    x0, y0 = max(0, left), max(0, top)
    x1, y1 = min(iw, left + target_w), min(ih, top + target_h)
    if x1 <= x0 or y1 <= y0:
        return img_bgr
    cx0, cy0 = x0 - left, y0 - top
    patch = cloth[cy0:cy0 + (y1 - y0), cx0:cx0 + (x1 - x0)]

    ca = (patch[:, :, 3].astype(np.float32) / 255.0)[..., np.newaxis]
    rgb = patch[:, :, :3].astype(np.float32)
    roi = img_bgr[y0:y1, x0:x1].astype(np.float32)
    blended = rgb * ca + roi * (1.0 - ca)
    out = img_bgr.copy()
    out[y0:y1, x0:x1] = blended.astype(np.uint8)
    return out


def _smart_crop(img_bgr: np.ndarray, face, out_w: int, out_h: int,
                bg_bgr: tuple) -> np.ndarray:
    """按人脸框智能裁切：头顶留白约 10%、脸高约占总高 60%、水平居中。"""
    ih, iw = img_bgr.shape[:2]
    aspect = out_w / out_h

    if face is not None:
        fx, fy, fw, fh = face
        crop_h = fh / 0.60
        crop_w = crop_h * aspect
        cx = fx + fw / 2
        top = fy - 0.10 * crop_h
        left = cx - crop_w / 2
    else:
        # 无人脸时退化为居中裁切
        crop_h = min(ih, iw / aspect)
        crop_w = crop_h * aspect
        left = (iw - crop_w) / 2
        top = (ih - crop_h) / 2

    cw, ch = int(round(crop_w)), int(round(crop_h))
    x0, y0 = int(round(left)), int(round(top))
    x1, y1 = x0 + cw, y0 + ch

    # 贴到背景色画布上（允许裁切框超出原图，超出部分补背景色）
    canvas = np.full((ch, cw, 3), bg_bgr, dtype=np.uint8)
    sx0, sy0 = max(0, x0), max(0, y0)
    sx1, sy1 = min(iw, x1), min(ih, y1)
    if sx1 > sx0 and sy1 > sy0:
        canvas[sy0 - y0:sy0 - y0 + (sy1 - sy0), sx0 - x0:sx0 - x0 + (sx1 - sx0)] = \
            img_bgr[sy0:sy1, sx0:sx1]

    return cv2.resize(canvas, (out_w, out_h), interpolation=cv2.INTER_AREA)


def _beautify(img_bgr: np.ndarray) -> np.ndarray:
    """磨皮（双边滤波）+ 轻微亮度提升。"""
    smooth = cv2.bilateralFilter(img_bgr, d=9, sigmaColor=75, sigmaSpace=75)
    out = cv2.addWeighted(smooth, 1.0, np.zeros_like(smooth), 0, 8)  # 亮度 +8
    return out


def _apply_watermark(img_bgr: np.ndarray) -> np.ndarray:
    """PIL 斜向平铺半透明文字水印。"""
    from PIL import Image, ImageDraw, ImageFont

    base = Image.fromarray(cv2.cvtColor(img_bgr, cv2.COLOR_BGR2RGB)).convert("RGBA")
    w, h = base.size
    overlay = Image.new("RGBA", base.size, (0, 0, 0, 0))
    draw = ImageDraw.Draw(overlay)

    font_size = max(16, w // 12)
    font = None
    for fp in _FONT_CANDIDATES:
        if os.path.isfile(fp):
            try:
                font = ImageFont.truetype(fp, font_size)
                break
            except Exception:
                continue
    if font is None:
        font = ImageFont.load_default()

    # 单层文字瓦片 -> 旋转 -> 平铺
    tile = Image.new("RGBA", (w * 2, h * 2), (0, 0, 0, 0))
    tdraw = ImageDraw.Draw(tile)
    step_x, step_y = font_size * 8, font_size * 4
    for ty in range(0, h * 2, step_y):
        for tx in range(0, w * 2, step_x):
            tdraw.text((tx, ty), WATERMARK_TEXT, font=font, fill=(255, 255, 255, 90))
    tile = tile.rotate(30, resample=Image.BILINEAR, center=(w, h))
    overlay.alpha_composite(tile, (0, 0))

    out = Image.alpha_composite(base, overlay).convert("RGB")
    return cv2.cvtColor(np.array(out), cv2.COLOR_RGB2BGR)


def generate_idphoto(image_path: str, out_dir: str, width: int = 295, height: int = 413,
                     background: str = "blue", beautify: bool = True,
                     watermark: bool = False, hd: bool = False,
                     cloth_path: str = "") -> dict:
    t0 = time.time()
    bg_bgr = tools.parse_background(background)

    img = image_io.read_image(image_path)
    img = image_io.limit_side(img, COMPOSITE_MAX_SIDE)

    alpha = matting.segment(img)  # 模型不可用时抛 RuntimeError
    face = _detect_face(img)

    # 换装（可选）
    if cloth_path:
        img = _apply_cloth(img, face, cloth_path)

    # 换底
    out = tools.apply_background(img, alpha, bg_bgr)

    # 美颜（在裁切前对整图做，作用于前景区域）
    if beautify:
        fg = _beautify(out)
        a3 = (alpha > 0.5).astype(np.float32)[..., np.newaxis]
        out = (fg.astype(np.float32) * a3 + out.astype(np.float32) * (1 - a3)).astype(np.uint8)

    # 智能裁切 + 精确尺寸
    final = _smart_crop(out, face, width, height, bg_bgr)

    # 水印
    if watermark:
        final = _apply_watermark(final)

    name = uuid.uuid4().hex
    result_path = image_io.save_jpeg(final, f"{out_dir.rstrip('/')}/{name}.jpg", quality=95)

    hd_path = None
    if hd:
        hd_img = _smart_crop(out, face, width * 2, height * 2, bg_bgr)
        hd_path = image_io.save_jpeg(hd_img, f"{out_dir.rstrip('/')}/{name}_hd.jpg", quality=95)

    return {
        "result_path": result_path,
        "hd_path": hd_path,
        "processing_ms": int((time.time() - t0) * 1000),
        "width": width,
        "height": height,
    }
