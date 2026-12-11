"""Render the complete HTTP exchange catalog from a pinned API checkout."""
from html import escape
import json
from urllib.parse import urlencode


def example(value):
    text = value if isinstance(value, str) else json.dumps(value, ensure_ascii=False, indent=2)
    return escape(text)


def endpoint(key, entry):
    method, path, access = (entry[k] for k in ("method", "path", "access"))
    route = method + " " + path
    if entry["query"]:
        route += "?" + urlencode(entry["query"])
    headers = [f"{k}: {v}" for k, v in entry["headers"].items()]
    request = escape("\n".join([route, *headers]))
    if "request" in entry:
        body = entry["request"]["value"]
        if entry["headers"].get("Content-Type") == "multipart/form-data":
            request += "\n\n" + escape("\n".join(f"{k} = {v}" for k, v in body.items()))
        else:
            request += "\n\n" + example(body)
    status = str(entry["status"])
    if entry["responseType"]:
        status += " · " + escape(entry["responseType"])
    response = example(entry["response"]["value"]) if "response" in entry else "No response body."
    brief = entry["summary"]
    description = f"<p>{escape(brief)}</p>" if brief != method + " " + path else ""
    terms = escape(f"{route} {access} {brief}".lower(), quote=True)
    return f'''<details class="endpoint" id="{key}" data-search="{terms}">
      <summary><span class="method">{method}</span><span>{escape(path)}</span></summary>
      {description}<p>{escape(access)}</p>
      <h3>Request</h3><pre><code>{request}</code></pre>
      {"" if "request" in entry else "<small>No request body.</small>"}
      <h3>Response · {status}</h3><pre><code>{response}</code></pre>
      <small><a href="#{key}">Link to this endpoint</a></small>
    </details>'''


def render(template, catalog):
    groups = {"content-api": [], "admin": [], "agent": []}
    titles = {"content-api": "Content and delivery", "admin": "Administration", "agent": "Agent API"}
    for key, entry in sorted(catalog.items(), key=lambda item: (item[1]["path"], item[1]["method"])):
        group = "admin" if "/admin/" in entry["path"] else "agent" if "/agent/" in entry["path"] else "content-api"
        groups[group].append(endpoint(key, entry))
    parts = [f'<section class="route-group" id="{key}"><h2>{titles[key]}</h2>' + "\n".join(items) + "</section>" for key, items in groups.items()]
    error = {"error": {"code": "api_disabled", "message": "The public API is disabled.", "details": None}}
    return template.replace("<!-- endpoint catalog -->", "\n".join(parts)).replace("<!-- error sample -->", example(error))
