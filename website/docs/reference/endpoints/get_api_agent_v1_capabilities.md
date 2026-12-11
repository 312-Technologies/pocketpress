# GET /api/agent/v1/capabilities

GET /api/agent/v1/capabilities

Access: Agent key

## Request

```http
GET /api/agent/v1/capabilities
Authorization: Bearer EXAMPLE_AGENT_KEY
```

## Response · 200 application/json

```json
{
  "name": "Editorial agent",
  "scopes": [
    "content:read",
    "draft:write",
    "media:read",
    "preview:read"
  ]
}
```

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
