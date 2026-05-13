import os
import shutil

from . import config


def _resolve(path: str) -> str:
    base = os.path.realpath(config.STORAGE_DIR)
    full = os.path.realpath(os.path.join(base, path))
    if not full.startswith(base + os.sep):
        raise ValueError(f"Path traversal not allowed: {path!r}")
    return full


def read(path: str) -> bytes:
    with open(_resolve(path), "rb") as f:
        return f.read()


def write(path: str, data: bytes) -> None:
    dest = _resolve(path)
    os.makedirs(os.path.dirname(dest), exist_ok=True)
    with open(dest, "wb") as f:
        f.write(data)


def append(path: str, data: bytes) -> None:
    dest = _resolve(path)
    os.makedirs(os.path.dirname(dest), exist_ok=True)
    with open(dest, "ab") as f:
        f.write(data)


def delete(path: str) -> None:
    os.remove(_resolve(path))


def copy(src: str, dst: str) -> None:
    dst_path = _resolve(dst)
    os.makedirs(os.path.dirname(dst_path), exist_ok=True)
    shutil.copy2(_resolve(src), dst_path)


def move(src: str, dst: str) -> None:
    dst_path = _resolve(dst)
    os.makedirs(os.path.dirname(dst_path), exist_ok=True)
    shutil.move(_resolve(src), dst_path)


def list_files() -> list[str]:
    base = config.STORAGE_DIR
    if not os.path.isdir(base):
        return []
    result = []
    for root, _, files in os.walk(base):
        for name in files:
            rel = os.path.relpath(os.path.join(root, name), base)
            result.append(rel.replace(os.sep, "/"))
    return sorted(result)
