"""Build the static PocketPress website, guides and search discovery files."""
from html import escape, unescape
from pathlib import Path
import json
import re

from llm_docs import build as build_llm_docs, pin_revision
from site_pages import build_features, seo, write_sitemap
from reference import render
from syntax import code_markup

root = Path(__file__).resolve().parent


def build_page(source, stylesheet, script, path, crumbs):
    destination = path.strip("/") + "/index.html" if path != "/" else "index.html"
    page = (root / source).read_text()
    if source == "page.html":
        prompt = (root / "docs/blog-prompt.md").read_text().strip()
        page = page.replace("<!-- blog prompt excerpt -->", escape(prompt.partition("\n\n")[0]))
        page = page.replace("<!-- blog integration prompt -->", escape(prompt))
    if source in ("docs.html", "reference.html"):
        page = pin_revision(page)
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
    page = re.sub(r'(?<!/)assets/[\w-]+\.(?:webp|svg|woff2|png|ico)', lambda m: '/' + m[0], page)
    page = seo(page, path, crumbs)
    notices = "\n".join(path.read_text() for path in sorted((root / "assets").glob("*-license.txt")))
    page = page.replace("</head>", f"<!-- Bundled asset licenses\n{notices}\n-->\n</head>")
    path = root / destination
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(page)


if __name__ == "__main__":
    home = ("PocketPress", "/")
    docs = ("Docs", "/docs/")
    pages = [
        ("page.html", "style.css", "tour.js", "/", []),
        ("install.html", "install.css", "setup.js", "/install/", [home, ("Install PocketPress", "/install/")]),
        ("docs.html", "docs.css", None, "/docs/", [home, docs]),
        ("reference.html", "docs.css", "reference.js", "/docs/reference/", [home, docs, ("API Reference", "/docs/reference/")]),
    ]
    for args in pages:
        build_page(*args)
    feature_routes, markdown_entries = build_features()
    build_llm_docs(markdown_entries)
    write_sitemap([page[3] for page in pages] + feature_routes)
