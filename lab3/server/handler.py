from http.server import BaseHTTPRequestHandler

from . import response, router

_ROUTES = {
    "GET": router.handle_get,
    "PUT": router.handle_put,
    "POST": router.handle_post,
    "DELETE": router.handle_delete,
    "COPY": router.handle_copy,
    "MOVE": router.handle_move,
    "OPTIONS": router.handle_options,
}


class FileStorageHandler(BaseHTTPRequestHandler):
    def _dispatch(self) -> None:
        fn = _ROUTES.get(self.command)
        if fn is None:
            response.send_error(self, 405, "Method Not Allowed")
            return
        try:
            fn(self)
        except Exception as exc:
            response.send_error(self, 500, f"Internal server error: {exc}")

    def do_GET(self) -> None:
        self._dispatch()

    def do_PUT(self) -> None:
        self._dispatch()

    def do_POST(self) -> None:
        self._dispatch()

    def do_DELETE(self) -> None:
        self._dispatch()

    def do_COPY(self) -> None:
        self._dispatch()

    def do_MOVE(self) -> None:
        self._dispatch()

    def do_OPTIONS(self) -> None:
        self._dispatch()

    def log_message(self, format: str, *args: object) -> None:
        print(f"[{self.address_string()}] {format % args}")
