"""图像读写工具：本地路径 / base64 读取、BGR<->RGB、JPEG 保存。"""
import base64
import os

import cv2
import numpy as np


def read_image(image_path: str) -> np.ndarray:
    """从本地路径读取图片，返回 BGR ndarray。失败抛 ValueError。"""
    if not image_path or not os.path.isfile(image_path):
        raise ValueError(f"图片文件不存在: {image_path}")
    img = cv2.imread(image_path, cv2.IMREAD_COLOR)
    if img is None:
        raise ValueError(f"图片解码失败: {image_path}")
    return img


def read_image_base64(b64: str) -> np.ndarray:
    """从 base64 字符串解码图片，返回 BGR ndarray。"""
    if "," in b64:
        b64 = b64.split(",", 1)[1]
    data = base64.b64decode(b64)
    arr = np.frombuffer(data, dtype=np.uint8)
    img = cv2.imdecode(arr, cv2.IMREAD_COLOR)
    if img is None:
        raise ValueError("base64 图片解码失败")
    return img


def limit_side(img: np.ndarray, max_side: int) -> np.ndarray:
    """等比缩小使长边 <= max_side。已小于则原样返回。"""
    h, w = img.shape[:2]
    m = max(h, w)
    if m <= max_side:
        return img
    scale = max_side / m
    return cv2.resize(img, (int(w * scale), int(h * scale)), interpolation=cv2.INTER_AREA)


def bgr2rgb(img: np.ndarray) -> np.ndarray:
    return cv2.cvtColor(img, cv2.COLOR_BGR2RGB)


def rgb2bgr(img: np.ndarray) -> np.ndarray:
    return cv2.cvtColor(img, cv2.COLOR_RGB2BGR)


def save_jpeg(img: np.ndarray, path: str, quality: int = 95) -> str:
    """保存 BGR 图片为 JPEG，返回路径。"""
    os.makedirs(os.path.dirname(os.path.abspath(path)), exist_ok=True)
    ok = cv2.imwrite(path, img, [cv2.IMWRITE_JPEG_QUALITY, quality])
    if not ok:
        raise ValueError(f"图片保存失败: {path}")
    return path
