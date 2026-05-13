import os
from http.server import HTTPServer

from . import config
from .handler import FileStorageHandler


def main() -> None:
    os.makedirs(config.STORAGE_DIR, exist_ok=True)
    server = HTTPServer((config.HOST, config.PORT), FileStorageHandler)
    print(f"File storage server running at http://{config.HOST}:{config.PORT}/files/")
    print(f"Storage directory: {os.path.abspath(config.STORAGE_DIR)}")
    print("Press Ctrl+C to stop.")
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        print("\nServer stopped.")


if __name__ == "__main__":
    main()
