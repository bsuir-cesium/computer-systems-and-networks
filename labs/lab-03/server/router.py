import json
import mimetypes
from http.server import BaseHTTPRequestHandler
from urllib.parse import unquote, urlparse

from . import response, storage


def _extract_path(uri: str) -> str:
    """Extract file path from a URI, URL, or plain filename."""
    path = unquote(urlparse(uri).path or uri)
    if path.startswith("/files/"):
        return path[7:]
    if path in ("/files", "/files/"):
        return ""
    return path.lstrip("/")


def _read_body(handler: BaseHTTPRequestHandler) -> bytes:
    length = int(handler.headers.get("Content-Length", 0))
    return handler.rfile.read(length) if length > 0 else b""


def handle_get(handler: BaseHTTPRequestHandler) -> None:
    path = _extract_path(handler.path)
    if not path:
        body = json.dumps(storage.list_files()).encode()
        response.ok(handler, body, "application/json")
        return
    try:
        data = storage.read(path)
        content_type = mimetypes.guess_type(path)[0] or "application/octet-stream"
        response.ok(handler, data, content_type)
    except FileNotFoundError:
        response.send_error(handler, 404, "File not found")
    except ValueError as e:
        response.send_error(handler, 400, str(e))


def handle_put(handler: BaseHTTPRequestHandler) -> None:
    path = _extract_path(handler.path)
    if not path:
        response.send_error(handler, 400, "Filename required")
        return
    try:
        storage.write(path, _read_body(handler))
        response.created(handler)
    except ValueError as e:
        response.send_error(handler, 400, str(e))


def handle_post(handler: BaseHTTPRequestHandler) -> None:
    path = _extract_path(handler.path)
    if not path:
        response.send_error(handler, 400, "Filename required")
        return
    try:
        storage.append(path, _read_body(handler))
        response.ok(handler)
    except ValueError as e:
        response.send_error(handler, 400, str(e))


def handle_delete(handler: BaseHTTPRequestHandler) -> None:
    path = _extract_path(handler.path)
    if not path:
        response.send_error(handler, 400, "Filename required")
        return
    try:
        storage.delete(path)
        response.no_content(handler)
    except FileNotFoundError:
        response.send_error(handler, 404, "File not found")
    except ValueError as e:
        response.send_error(handler, 400, str(e))


def handle_copy(handler: BaseHTTPRequestHandler) -> None:
    src = _extract_path(handler.path)
    dst = _extract_path(handler.headers.get("Destination", ""))
    if not src:
        response.send_error(handler, 400, "Source filename required")
        return
    if not dst:
        response.send_error(handler, 400, "Destination header required")
        return
    try:
        storage.copy(src, dst)
        response.created(handler)
    except FileNotFoundError:
        response.send_error(handler, 404, "Source file not found")
    except ValueError as e:
        response.send_error(handler, 400, str(e))


def handle_move(handler: BaseHTTPRequestHandler) -> None:
    src = _extract_path(handler.path)
    dst = _extract_path(handler.headers.get("Destination", ""))
    if not src:
        response.send_error(handler, 400, "Source filename required")
        return
    if not dst:
        response.send_error(handler, 400, "Destination header required")
        return
    try:
        storage.move(src, dst)
        response.ok(handler)
    except FileNotFoundError:
        response.send_error(handler, 404, "Source file not found")
    except ValueError as e:
        response.send_error(handler, 400, str(e))


def handle_options(handler: BaseHTTPRequestHandler) -> None:
    response.no_content(handler)
