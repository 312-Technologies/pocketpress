"""Build the PocketPress website pages as self-contained HTML files."""
from base64 import b64encode
from html import escape, unescape
from pathlib import Path
import json
import re

from llm_docs import build as build_llm_docs
from reference import render
from syntax import code_markup

root = Path(__file__).resolve().parent


def asset_uri(match):
    path = root / match.group(0)
    mime = {".svg": "image/svg+xml", ".webp": "image/webp", ".woff2": "font/woff2", ".png": "image/png", ".ico": "image/x-icon"}[path.suffix]
    data = b64encode(path.read_bytes()).decode("ascii")
    return f"data:{mime};base64,{data}"


def build_page(source, stylesheet, script, destination):
    page = (root / source).read_text()
    if source == "page.html":
        prompt = (root / "docs/blog-prompt.md").read_text().strip()
        page = page.replace("<!-- blog integration prompt -->", escape(prompt))
    if source == "reference.html":
        catalog = json.loads((root / "docs/reference/examples.json").read_text())
        page = render(page, catalog)
    if source == "docs.html":
        page = re.sub(
            r'<pre><code data-lang="([a-z]+)">(.*?)</code></pre>',
            lambda m: f'<pre><code data-lang="{m[1]}">{code_markup(unescape(m[2]), m[1])}</code></pre>',
            page, flags=re.DOTALL,
        )
    css = (root / stylesheet).read_text()
    page = page.replace(f'<link rel="stylesheet" href="{stylesheet}">', f"<style>\n{css}</style>")
    if script:
        page = page.replace(f'  <script defer src="{script}"></script>\n', '')
        page = page.replace('</body>', '<script>\n' + (root / script).read_text() + '\n</script>\n</body>')
    if '<!-- embedded Dokploy Compose -->' in page:
        compose = (root.parent / 'docs/examples/dokploy.compose.yaml').read_text()
        page = page.replace('<!-- embedded Dokploy Compose -->', f'<template id="install-compose">{escape(compose)}</template>')
    page = re.sub(r'assets/[\w-]+\.(?:webp|svg|woff2|png|ico)', asset_uri, page)
    notices = "\n".join(path.read_text() for path in sorted((root / "assets").glob("*-license.txt")))
    page = page.replace("</head>", f"<!-- Bundled asset licenses\n{notices}\n-->\n</head>")
    path = root / destination
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(page)


if __name__ == "__main__":
    build_page("page.html", "style.css", "tour.js", "index.html")
    build_page("install.html", "install.css", "setup.js", "install/index.html")
    build_page("docs.html", "docs.css", None, "docs/index.html")
    build_page("reference.html", "docs.css", "reference.js", "docs/reference/index.html")
    build_llm_docs()
