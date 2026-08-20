"""工具：换底（recolor）+ 6 寸拼版（layout）。"""
import time
import uuid

import cv2
import numpy as np

from ..utils import image_io
from . import matting

# 换底时原图长边上限
COMPOSITE_MAX_SIDE = 1280

PRESET_COLORS = {
    "red": (217, 0, 27),     # #D9001B RGB
    "blue": (67, 142, 219),  # #438EDB RGB
    "white": (255, 255, 255),
}


def parse_background(background: str) -> tuple:
    """解析背景色，返回 BGR 元组。支持 red|blue|white|#RRGGBB。"""
    bg = (background or "blue").strip().lower()
    if bg in PRESET_COLORS:
        r, g, b = PRESET_COLORS[bg]
        return (b, g, r)
    if bg.startswith("#") and len(bg) == 7:
        try:
            r = int(bg[1:3], 16)
            g = int(bg[3:5], 16)
            b = int(bg[5:7], 16)
            return (b, g, r)
        except ValueError:
            pass
    raise ValueError(f"不支持的背景色: {background}（支持 red|blue|white|#RRGGBB）")


def apply_background(img_bgr: np.ndarray, alpha: np.ndarray, bg_bgr: tuple) -> np.ndarray:
    """用 alpha matte 将前景合成到纯色背景上，边缘 1px 高斯柔化。"""
    a = alpha.astype(np.float32)
    a = cv2.GaussianBlur(a, (3, 3), 0)  # 边缘柔化
    a = np.clip(a, 0.0, 1.0)[..., np.newaxis]
    bg = np.full_like(img_bgr, bg_bgr, dtype=np.float32)
    out = img_bgr.astype(np.float32) * a + bg * (1.0 - a)
    return out.astype(np.uint8)


def recolor(image_path: str, out_dir: str, background: str) -> dict:
    """分割换底（不裁切，保持原尺寸）。"""
    t0 = time.time()
    bg_bgr = parse_background(background)
    img = image_io.read_image(image_path)
    img = image_io.limit_side(img, COMPOSITE_MAX_SIDE)
    alpha = matting.segment(img)
    out = apply_background(img, alpha, bg_bgr)
    result_path = image_io.save_jpeg(out, f"{out_dir.rstrip('/')}/{uuid.uuid4().hex}.jpg")
    return {"result_path": result_path, "processing_ms": int((time.time() - t0) * 1000)}


def layout(image_path: str, out_dir: str, count: int,
           photo_w: int = 295, photo_h: int = 413) -> dict:
    """6 寸相纸 4R = 1200x1800（300dpi 竖版）白底拼版。6 张=2列3行，8 张=2列4行。"""
    t0 = time.time()
    if count == 6:
        cols, rows = 2, 3
    elif count == 8:
        cols, rows = 2, 4
    else:
        raise ValueError("count 仅支持 6 或 8")

    paper_w, paper_h = 1200, 1800
    img = image_io.read_image(image_path)
    photo = cv2.resize(img, (photo_w, photo_h), interpolation=cv2.INTER_AREA)

    paper = np.full((paper_h, paper_w, 3), 255, dtype=np.uint8)
    gap_x = (paper_w - cols * photo_w) // (cols + 1)
    gap_y = (paper_h - rows * photo_h) // (rows + 1)
    if gap_x < 0 or gap_y < 0:
        raise ValueError("照片尺寸过大，无法排入 6 寸相纸")

    idx = 0
    for r in range(rows):
        for c in range(cols):
            if idx >= count:
                break
            x = gap_x + c * (photo_w + gap_x)
            y = gap_y + r * (photo_h + gap_y)
            paper[y:y + photo_h, x:x + photo_w] = photo
            idx += 1

    result_path = image_io.save_jpeg(paper, f"{out_dir.rstrip('/')}/{uuid.uuid4().hex}.jpg")
    return {"result_path": result_path, "processing_ms": int((time.time() - t0) * 1000)}
