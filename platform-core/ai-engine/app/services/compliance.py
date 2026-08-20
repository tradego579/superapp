"""合规检测：人脸占比、居中、上部留白、双眼可见、人脸完整。"""
import cv2

from ..utils import image_io
from . import quality

MAX_SIDE = 640

_eye_cascade = None


def _get_eye_cascade():
    global _eye_cascade
    if _eye_cascade is None:
        _eye_cascade = cv2.CascadeClassifier(
            cv2.data.haarcascades + "haarcascade_eye.xml"
        )
    return _eye_cascade


def check_compliance(image_path: str) -> dict:
    img = image_io.read_image(image_path)
    img = image_io.limit_side(img, MAX_SIDE)
    ih, iw = img.shape[:2]
    gray = cv2.cvtColor(img, cv2.COLOR_BGR2GRAY)

    faces = quality.detect_faces(gray)
    issues = []

    if len(faces) == 0:
        issues.append({
            "code": "no_face",
            "message": "未检测到人脸，请正对镜头拍摄",
            "box": None,
        })
        return {"pass": False, "issues": issues}
    if len(faces) > 1:
        issues.append({
            "code": "multi_face",
            "message": "检测到多个人脸，请确保画面中只有一人",
            "box": None,
        })
        return {"pass": False, "issues": issues}

    x, y, w, h = faces[0]
    box = {"x": x, "y": y, "w": w, "h": h}

    # 人脸占比：脸宽/图宽 应在 0.25~0.75
    ratio = w / iw
    if ratio < 0.25:
        issues.append({"code": "face_too_small", "message": "人物距离过远，请靠近镜头", "box": box})
    elif ratio > 0.75:
        issues.append({"code": "face_too_large", "message": "人物距离过近，请远离镜头", "box": box})

    # 人脸水平居中：中心偏移 < 10%
    offset = abs((x + w / 2) - iw / 2) / iw
    if offset >= 0.10:
        issues.append({"code": "off_center", "message": "人物未居中", "box": box})

    # 人脸上部留白：脸顶距图顶 > 8%
    if y / ih <= 0.08:
        issues.append({"code": "no_headroom", "message": "头顶留白不足，请在头顶上方留出空间", "box": box})

    # 双眼可见：脸框内检测 >= 1 只眼
    face_roi = gray[y:y + h, x:x + w]
    eyes = _get_eye_cascade().detectMultiScale(
        face_roi, scaleFactor=1.1, minNeighbors=5, minSize=(15, 15)
    )
    if len(eyes) < 1:
        issues.append({"code": "eyes_not_visible", "message": "未检测到双眼，请睁眼并正对镜头", "box": box})

    # 人脸完整：脸框不贴边
    margin = 2
    if x <= margin or y <= margin or (x + w) >= iw - margin or (y + h) >= ih - margin:
        issues.append({"code": "face_incomplete", "message": "人脸不完整，请确保脸部完整入镜", "box": box})

    return {"pass": len(issues) == 0, "issues": issues}
