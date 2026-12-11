"""Build the portable landing page with no runtime file or network dependencies."""
from base64 import b64encode
from pathlib import Path
from html import escape
import re

root = Path(__file__).resolve().parent


def asset_uri(match):
    path = root / match.group(0)
    mime = {".svg": "image/svg+xml", ".webp": "image/webp", ".woff2": "font/woff2"}[path.suffix]
    data = b64encode(path.read_bytes()).decode("ascii")
    return f"data:{mime};base64,{data}"


def build():
    page = (root / "page.html").read_text()
    css = (root / "style.css").read_text()
    script = (root / "tour.js").read_text()
    page = page.replace('<link rel="stylesheet" href="style.css">', f"<style>\n{css}</style>")
    page = page.replace('  <script defer src="tour.js"></script>\n', '')
    compose = (root.parent / "docs/examples/dokploy.compose.yaml").read_text()
    page = page.replace("<!-- embedded Dokploy Compose -->", f'<template id="install-compose">{escape(compose)}</template>')
    page = page.replace('  <script defer src="setup.js"></script>\n', '')
    script += "\n" + (root / "setup.js").read_text()
    page = page.replace('</body>', f'<script>\n{script}</script>\n</body>')
    page = re.sub(r'assets/[\w-]+\.(?:webp|svg|woff2)', asset_uri, page)
    notices = "\n".join(path.read_text() for path in sorted((root / "assets").glob("*-license.txt")))
    page = page.replace("</head>", f"<!-- Bundled asset licenses\n{notices}\n-->\n</head>")
    (root / "index.html").write_text(page)


if __name__ == "__main__":
    build()
