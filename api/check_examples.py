"""Check the published request/response examples against the OpenAPI schemas."""
import json
from pathlib import Path

import yaml
from jsonschema import Draft202012Validator
from referencing import Registry, Resource
from referencing.jsonschema import DRAFT202012

root = Path(__file__).resolve().parent
spec = yaml.safe_load((root / "openapi.yaml").read_text())
catalog = json.loads((root / "examples.json").read_text())
base = (root / "openapi.yaml").as_uri()
registry = Registry().with_resource(base, Resource.from_contents(spec, default_specification=DRAFT202012))


def resolve(node):
    while "$ref" in node:
        parts = node["$ref"].removeprefix("#/").split("/")
        node = spec
        for part in parts:
            node = node[part.replace("~1", "/").replace("~0", "~")]
    return node


for key, entry in catalog.items():
    path = entry["path"]
    if path.startswith("/api/v1/redirects/"):
        path = "/api/v1/redirects/{collection}/{slug}"
    operation = spec["paths"][path][entry["method"].lower()]
    if resolve(operation.get("requestBody", {})).get("required") and "request" not in entry:
        raise ValueError(f"{key} missing required request example")
    for field in ("request", "response"):
        if field not in entry:
            continue
        if field == "request":
            body = resolve(operation["requestBody"])
            media = entry["headers"]["Content-Type"]
        else:
            body = resolve(operation["responses"][str(entry["status"])])
            media = entry["responseType"]
        schema = body["content"][media].get("schema", {})
        value = entry[field]["value"]
        if schema.get("contentMediaType") == "application/json" and "contentSchema" in schema:
            if not isinstance(value, str):
                raise ValueError(f"{key} {field} expected a JSON string")
            value = json.loads(value)
            schema = schema["contentSchema"]
        validator = Draft202012Validator({"$id": base + "?example", "components": spec["components"], **schema}, registry=registry)
        for error in validator.iter_errors(value):
            raise ValueError(f"{key} {field} {error.json_path}: {error.message}")
print(f"Validated examples for {len(catalog)} HTTP operations.")
