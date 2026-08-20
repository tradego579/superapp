"""质量检测：亮度、清晰度、人脸检测。"""
import cv2
import numpy as np

from ..utils import image_io

MAX_SIDE = 640

_face_cascade = None


def _get_face_cascade():
    global _face_cascade
    if _face_cascade is None:
        _face_cascade = cv2.CascadeClassifier(
            cv2.data.haarcascades + "haarcascade_frontalface_default.xml"
        )
    return _face_cascade


def detect_faces(gray: np.ndarray) -> list:
    """检测人脸框列表 [(x,y,w,h),...]，按面积降序。"""
    cascade = _get_face_cascade()
    faces = cascade.detectMultiScale(
        gray, scaleFactor=1.1, minNeighbors=5, minSize=(40, 40)
    )
    faces = sorted(faces, key=lambda f: f[2] * f[3], reverse=True)
    return [tuple(int(v) for v in f) for f in faces]


def check_quality(image_path: str) -> dict:
    img = image_io.read_image(image_path)
    img = image_io.limit_side(img, MAX_SIDE)
    gray = cv2.cvtColor(img, cv2.COLOR_BGR2GRAY)

    brightness = float(np.mean(gray))
    sharpness = float(cv2.Laplacian(gray, cv2.CV_64F).var())
    faces = detect_faces(gray)

    reasons = []
    if brightness < 50:
        reasons.append("照片太暗，请在光线充足处拍摄")
    elif brightness > 220:
        reasons.append("照片过曝，请避免强光直射")
    if sharpness < 60:
        reasons.append("照片模糊，请保持手机稳定后重新拍摄")
    if len(faces) == 0:
        reasons.append("未检测到人脸，请正对镜头拍摄")
    elif len(faces) > 1:
        reasons.append("检测到多个人脸，请确保画面中只有一人")

    face = None
    if len(faces) == 1:
        x, y, w, h = faces[0]
        face = {"x": x, "y": y, "w": w, "h": h}

    return {
        "pass": len(reasons) == 0,
        "reasons": reasons,
        "face": face,
        "metrics": {
            "brightness": round(brightness, 2),
            "sharpness": round(sharpness, 2),
            "face_count": len(faces),
        },
    }
