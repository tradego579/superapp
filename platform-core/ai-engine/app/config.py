"""环境变量配置。"""
import os

PORT = int(os.environ.get("PORT", "8001"))
HOST = os.environ.get("HOST", "127.0.0.1")
INTERNAL_TOKEN = os.environ.get("INTERNAL_TOKEN", "dev-internal-token")
MODEL_PATH = os.environ.get("MODEL_PATH", "models/u2net_human_seg.onnx")
MAX_SIDE = int(os.environ.get("MAX_SIDE", "480"))
