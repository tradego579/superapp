"""u2net ONNX 人像分割（懒加载单例，线程安全）。"""
import os
import threading

import cv2
import numpy as np

from .. import config

_lock = threading.Lock()
_session = None

INPUT_SIZE = 320
_MEAN = np.array([0.485, 0.456, 0.406], dtype=np.float32)
_STD = np.array([0.229, 0.224, 0.225], dtype=np.float32)


def model_available() -> bool:
    """模型文件是否存在（不触发加载）。"""
    return os.path.isfile(config.MODEL_PATH)


def _get_session():
    global _session
    if _session is not None:
        return _session
    with _lock:
        if _session is not None:
            return _session
        if not model_available():
            return None
        import onnxruntime as ort

        sess_options = ort.SessionOptions()
        sess_options.intra_op_num_threads = 2
        _session = ort.InferenceSession(
            config.MODEL_PATH,
            sess_options=sess_options,
            providers=["CPUExecutionProvider"],
        )
        return _session


def model_loaded() -> bool:
    return _session is not None


def segment(img_bgr: np.ndarray) -> np.ndarray:
    """人像分割，返回与原图同尺寸的 alpha matte（float32, 0~1）。

    模型不可用时抛 RuntimeError。
    """
    sess = _get_session()
    if sess is None:
        raise RuntimeError("AI模型未就绪")

    h, w = img_bgr.shape[:2]
    img = cv2.cvtColor(img_bgr, cv2.COLOR_BGR2RGB)
    img = cv2.resize(img, (INPUT_SIZE, INPUT_SIZE), interpolation=cv2.INTER_AREA)
    x = img.astype(np.float32) / 255.0
    x = (x - _MEAN) / _STD
    x = np.transpose(x, (2, 0, 1))[np.newaxis, ...]  # NCHW

    input_name = sess.get_inputs()[0].name
    with _lock:  # CPU 推理串行，避免内存峰值叠加
        out = sess.run(None, {input_name: x})[0]

    alpha = np.squeeze(out).astype(np.float32)
    mn, mx = float(alpha.min()), float(alpha.max())
    if mx - mn > 1e-6:
        alpha = (alpha - mn) / (mx - mn)
    else:
        alpha = np.zeros_like(alpha)
    alpha = cv2.resize(alpha, (w, h), interpolation=cv2.INTER_LINEAR)
    return np.clip(alpha, 0.0, 1.0)
