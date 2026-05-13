import json
from http.server import BaseHTTPRequestHandler


def send(
    handler: BaseHTTPRequestHandler,
    status: int,
    body: bytes = b"",
    content_type: str = "application/octet-stream",
) -> None:
    handler.send_response(status)
    handler.send_header("Content-Type", content_type)
    handler.send_header("Content-Length", str(len(body)))
    handler.send_header("Access-Control-Allow-Origin", "*")
    handler.send_header(
        "Access-Control-Allow-Methods", "GET, PUT, POST, DELETE, COPY, MOVE, OPTIONS"
    )
    handler.send_header("Access-Control-Allow-Headers", "Content-Type, Destination")
    handler.end_headers()
    if body:
        handler.wfile.write(body)


def ok(
    handler: BaseHTTPRequestHandler,
    body: bytes = b"",
    content_type: str = "application/octet-stream",
) -> None:
    send(handler, 200, body, content_type)


def created(handler: BaseHTTPRequestHandler) -> None:
    send(handler, 201)


def no_content(handler: BaseHTTPRequestHandler) -> None:
    send(handler, 204)


def send_error(handler: BaseHTTPRequestHandler, status: int, message: str) -> None:
    body = json.dumps({"error": message}).encode()
    send(handler, status, body, "application/json")
