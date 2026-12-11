"""Generate product pages and discovery metadata for the public website."""
from html import escape
import json
from pathlib import Path
from xml.etree import ElementTree as ET

from bs4 import BeautifulSoup

ROOT = Path(__file__).resolve().parent
SITE = "https://pocketpress.312.sh"
FEATURES = json.loads((ROOT / "features.json").read_text())
NAMES = {f["slug"]: f["name"] for f in FEATURES}
HUB_DESCRIPTION = "Explore PocketPress features for writing, editorial review, media, forms, content delivery and self-hosting. Choose a feature to see how it works."


def link(label, path):
    return f'<a href="{escape(path, quote=True)}">{escape(label)}</a>'


def route(feature):
    return "/features/" + feature["slug"] + "/"


def seo(page, path, crumbs, image="dashboard", image_alt="PocketPress blog dashboard"):
    head = BeautifulSoup(page.partition("</head>")[0], "html.parser")
    title = head.title.get_text(strip=True)
    description = head.find("meta", attrs={"name": "description"})["content"]
    url = SITE + path
    image_url = f"{SITE}/assets/{image}.webp"
    meta = {"og:type": "website", "og:site_name": "PocketPress", "og:title": title,
            "og:description": description, "og:url": url, "og:image": image_url, "og:image:alt": image_alt,
            "twitter:card": "summary_large_image", "twitter:title": title, "twitter:description": description,
            "twitter:image": image_url, "twitter:image:alt": image_alt}
    tags = [f'<link rel="canonical" href="{url}">']
    for key, value in meta.items():
        attr = "property" if key.startswith("og:") else "name"
        tags.append(f'<meta {attr}="{key}" content="{escape(value, quote=True)}">')
    site_id = SITE + "/#website"
    web_page = {"@type": "CollectionPage" if path == "/features/" else "WebPage", "@id": url+"#webpage",
                "url": url, "name": title, "description": description, "inLanguage": "en", "isPartOf": {"@id": site_id}}
    graph = [web_page]
    if path == "/":
        graph.append({"@type": "WebSite", "@id": site_id, "url": url, "name": "PocketPress", "inLanguage": "en"})
    elif crumbs:
        web_page["breadcrumb"] = {"@id": url+"#breadcrumb"}
        graph.append({"@type": "BreadcrumbList", "@id": url+"#breadcrumb", "itemListElement": [
            {"@type": "ListItem", "position": i, "name": name, "item": SITE + dest}
            for i, (name, dest) in enumerate(crumbs, 1)]})
    structured = json.dumps({"@context": "https://schema.org", "@graph": graph}, ensure_ascii=False).replace("<", r"\u003c")
    tags.append(f'<script type="application/ld+json">{structured}</script>')
    return page.replace("</head>", "\n".join(tags)+"\n</head>")


def feature_page(path, title, description, body, crumbs, **social):
    breadcrumbs = ' <span aria-hidden="true">/</span> '.join(
        link(label, dest) if dest != path else f'<span aria-current="page">{escape(label)}</span>'
        for label, dest in crumbs)
    html = f'''<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>{escape(title)} | PocketPress</title><meta name="description" content="{escape(description, quote=True)}">
<link rel="icon" href="/assets/pocketpress.svg"><link rel="stylesheet" href="/feature.css">
<link rel="alternate" type="text/markdown" href="{path}index.md"></head><body>
<a class="skip" href="#content">Skip to content</a>
<header><a class="brand" href="/"><img src="/assets/pocketpress.svg" width="30" height="30" alt="">PocketPress</a>
<nav class="links" aria-label="Main navigation"><a href="/features/">Features</a><a href="/docs/">Docs</a><a href="/docs/reference/">API Reference</a><a href="/install/">Install</a></nav></header>
<main id="content"><nav class="crumbs" aria-label="Breadcrumb">{breadcrumbs}</nav>{body}</main>
<footer><a href="/">PocketPress</a><a href="{path}index.md">View as Markdown</a></footer></body></html>'''
    output = ROOT / path.strip("/") / "index.html"
    output.parent.mkdir(parents=True, exist_ok=True)
    output.write_text(seo(html, path, crumbs, **social))


def build_features():
    home = ("PocketPress", "/")
    hub = ("Features", "/features/")
    routes = [hub[1]]
    groups = []
    markdown_entries = []
    for group in dict.fromkeys(f["group"] for f in FEATURES):
        cards = "".join(f'<div>{link(f["name"],route(f))}<p>{escape(f["description"])}</p></div>'
                        for f in FEATURES if f["group"] == group)
        groups.append(f'<section class="body-row"><h2>{escape(group)}</h2><div class="directory">{cards}</div></section>')
    intro = f'<div class="hero"><h1>PocketPress features</h1><p>{escape(HUB_DESCRIPTION)}</p></div>'
    feature_page(hub[1], "Blog publishing features", HUB_DESCRIPTION, intro+"".join(groups), [home, hub])
    hub_text = "# PocketPress features\n\n"+HUB_DESCRIPTION+"\n\n"+"\n".join(
        f'- [{f["name"]}]({SITE}{route(f)}index.md)' for f in FEATURES)
    markdown_entries.append(("features/index.md", "Feature directory", hub_text))
    for f in FEATURES:
        path = route(f)
        routes.append(path)
        social = {}
        if "image" in f:
            social = {"image": f["image"], "image_alt": f["alt"]}
            visual = f'<figure><img src="/assets/{f["image"]}.webp" alt="{escape(f["alt"])}" width="{f["width"]}" height="{f["height"]}"></figure>'
        else:
            visual = f'<pre class="sample">{escape(f["example"])}</pre>'
        body = f'<div class="hero"><div><h1>{escape(f["title"])}</h1><p class="lead">{escape(f["description"])}</p></div>{visual}</div>'
        for heading, paragraph in f["sections"]:
            body += f'<section class="body-row"><h2>{escape(heading)}</h2><p>{escape(paragraph)}</p></section>'
        related = "/features/" + f["related"] + "/"
        body += f'<nav class="resources" aria-label="Further reading">{link(*f["guide"])}{link(NAMES[f["related"]], related)}</nav>'
        feature_page(path, f["title"], f["description"], body, [home, hub, (f["name"],path)], **social)
        parts = ["# "+f["title"], f["description"]]
        if "example" in f:
            parts.append("```\n"+f["example"]+"\n```")
        parts.extend(f"## {heading}\n\n{paragraph}" for heading, paragraph in f["sections"])
        parts.append(f'[{f["guide"][0]}]({SITE}{f["guide"][1]}) · [{NAMES[f["related"]]}]({SITE}{related}index.md)')
        markdown_entries.append((path.strip("/")+"/index.md", f["name"], "\n\n".join(parts)))
    return routes, markdown_entries


def write_sitemap(routes):
    tree = ET.Element("urlset", xmlns="http://www.sitemaps.org/schemas/sitemap/0.9")
    for route_path in routes:
        item = ET.SubElement(tree, "url")
        ET.SubElement(item, "loc").text = SITE + route_path
    ET.indent(tree)
    ET.ElementTree(tree).write(ROOT/"sitemap.xml", encoding="utf-8", xml_declaration=True)
    (ROOT/"robots.txt").write_text(f"User-agent: *\nAllow: /\n\nSitemap: {SITE}/sitemap.xml\n")
