"""Publish plain-text documentation from the same pages and release as the website."""
import json
import posixpath
import re
import subprocess
from pathlib import Path
from urllib.parse import urljoin

import yaml
from bs4 import BeautifulSoup
from markdownify import MarkdownConverter

SITE = "https://pocketpress.312.sh"
ROOT = Path(__file__).resolve().parent
REPO = ROOT.parent
REPO_URL = "https://github.com/312-Technologies/pocketpress"
MD = MarkdownConverter(heading_style="ATX", escape_underscores=False,
                       code_language_callback=lambda pre: pre.code.get("data-lang", "") if pre.code else "")


def pin_revision(page):
    revision = (ROOT / "api-revision").read_text().strip()
    if not re.fullmatch(r"[a-f0-9]{40}", revision):
        raise ValueError("Expected the full API commit hash")
    return page.replace("{{api_revision}}", revision).replace("{{api_short}}", revision[:7])


def publish(path, text):
    file = ROOT / path
    file.parent.mkdir(parents=True, exist_ok=True)
    file.write_text(text.strip() + "\n")


def markdown(tag, base):
    for a in tag.select("a[href]"):
        a["href"] = urljoin(base, a["href"])
    return MD.convert_soup(tag).strip()


def release_guides(revision):
    checkout = REPO / "contract-source"
    if checkout.is_dir():
        files = [p.relative_to(checkout).as_posix() for p in (checkout / "docs").rglob("*.md")]
        def read(name):
            return (checkout / name).read_text()
    else:
        files = subprocess.check_output(
            ["git", "ls-tree", "-r", "--name-only", revision, "docs"], cwd=REPO, text=True
        ).splitlines()
        def read(name):
            return subprocess.check_output(["git", "show", f"{revision}:{name}"], cwd=REPO, text=True)
    names = ["README.md", "sdk/README.md", "e2e/README.md", *sorted(f for f in files if f.endswith(".md"))]
    sources = {name: read(name) for name in names}
    sources["docs/dokploy.md"] = (REPO / "docs/dokploy.md").read_text()
    for name, body in sources.items():
        def link(match):
            target = match[1]
            if target.startswith(("#", "/", "http:", "https:", "mailto:")):
                return match[0]
            filename, sep, anchor = target.partition("#")
            dest = posixpath.normpath(posixpath.join(posixpath.dirname(name), filename))
            url = (SITE + "/docs/guides/" + dest if dest in sources else
                   f"{REPO_URL}/blob/{'main' if name == 'docs/dokploy.md' else revision}/{dest}")
            return "](" + url + sep + anchor + ")"
        # Preserve code examples and import fixtures verbatim.
        chunks = re.split(r"(^```[^\n]*\n[\s\S]*?^```[^\n]*$)", body, flags=re.M)
        body = "".join(chunk if i % 2 else re.sub(r"\]\(([^\s)]+)\)", link, chunk) for i, chunk in enumerate(chunks))
        title = re.search(r"^# (.+)$", body, re.M)
        yield ("docs/guides/" + name, title[1] if title else "Sample Markdown import", body)


def build(feature_entries):
    revision = (ROOT / "api-revision").read_text().strip()
    docs = BeautifulSoup(pin_revision((ROOT / "docs.html").read_text()), "html.parser")
    docs.select_one(".doc-formats").decompose()
    docs.select_one(".reference-cta")["href"] = "/docs/reference/index.md"
    guide = markdown(docs.article, SITE + "/docs/")
    install = BeautifulSoup((ROOT / "install.html").read_text(), "html.parser")
    install_md = ["# Install PocketPress", f"[Open the token generator]({SITE}/install/)"]
    install_md.extend(markdown(p, SITE + "/install/") for p in install.select("#token-generator p:not([hidden])"))
    install_md.insert(3, "Choose **Generate tokens**. Save PP_SETUP_TOKEN, PP_APP_SECRET and PP_ENCRYPTION_KEY with **Copy all as .env** or **Download .txt**.")
    install_md.extend(markdown(section, SITE + "/install/") for section in install.select(".install-guide section"))
    entries = [("docs/index.md", "Content API quickstart", guide),
               ("docs/install.md", "Installation and tokens", "\n\n".join(install_md)),
               ("docs/blog-prompt.md", "AI editor integration prompt", (ROOT / "docs/blog-prompt.md").read_text()),
               *release_guides(revision), *feature_entries]
    catalog = json.loads((ROOT / "docs/reference/examples.json").read_text())
    reference = BeautifulSoup((ROOT / "docs/reference/index.html").read_text(), "html.parser")
    reference.select_one(".doc-formats").decompose()
    intro = markdown(reference.select_one("article .intro"), SITE + "/docs/reference/")
    intro += "\n\n" + markdown(reference.select_one("article > section"), SITE + "/docs/reference/")
    spec = yaml.safe_load((ROOT / "docs/reference/openapi.yaml").read_text())
    all_routes = []
    for group in reference.select("section.route-group"):
        group_text = ["## " + group.h2.get_text(strip=True)]
        for detail in group.select("details.endpoint"):
            key = detail["id"]
            entry = catalog[key]
            label = entry["method"] + " " + entry["path"]
            request, response = [pre.get_text() for pre in detail.select("pre")]
            status = str(entry["status"])
            media = entry["responseType"] or ""
            language = "json" if media == "application/json" else "xml" if "xml" in media else "text"
            path = f"docs/reference/endpoints/{key}.md"
            body = (f"# {label}\n\n{entry['summary']}\n\nAccess: {entry['access']}\n\n"
                    f"## Request\n\n```http\n{request}\n```\n\n"
                    f"## Response · {status}{(" " + media) if media else ""}\n\n```{language}\n{response}\n```")
            route = entry["path"]
            if route.startswith("/api/v1/redirects/"):
                route = "/api/v1/redirects/{collection}/{slug}"
            item = spec["paths"][route]
            operation = item[entry["method"].lower()]
            if "/analytics/" in route:
                body += "\n\n" + operation["description"]
            params = [*item.get("parameters", []), *operation.get("parameters", [])]
            if params:
                lines = []
                for param in params:
                    if "$ref" in param:
                        param = spec["components"]["parameters"][param["$ref"].split("/")[-1]]
                    required = "required" if param.get("required") else "optional"
                    lines.append(f"- `{param['name']}` ({param['in']}, {required}). {param.get('description', '')}".rstrip())
                body += "\n\n## Parameters\n\n" + "\n".join(lines)
            body += "\n\nDocumented response codes: " + ", ".join(map(str, operation["responses"]))
            body += f"\n\n[Request and response schemas]({SITE}/docs/reference/openapi.yaml)"
            publish(path, body)
            group_text.append(f"[{label}]({SITE}/{path})")
            all_routes.append(body)
        intro += "\n\n" + "\n\n".join(group_text)
    assert len(all_routes) == len(catalog), "Missing Markdown endpoint"
    entries.append(("docs/reference/index.md", "API Reference and individual endpoint examples", intro))
    index = ["# PocketPress", "> Self-hosted blog infrastructure. Use the Content API for frontend reads, the Admin API for administration and the Agent API for scoped agent operations.", "## Guides and API reference"]
    full = ["# PocketPress documentation"]
    for path, title, body in entries:
        publish(path, body)
        index.append(f"- [{title}]({SITE}/{path})")
        full.append(body)
    index.extend(["## Machine-readable files",
                  f"- [OpenAPI 3.1 schema]({SITE}/docs/reference/openapi.yaml)",
                  f"- [Request and response examples]({SITE}/docs/reference/examples.json)",
                  f"- [Complete documentation in one file]({SITE}/llms-full.txt)"])
    publish("llms.txt", "\n".join(line if line.startswith("-") else "\n"+line+"\n" for line in index))
    publish("llms-full.txt", "\n\n---\n\n".join([*full, *all_routes]))
