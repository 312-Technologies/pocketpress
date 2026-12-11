# GET /api/agent/v1/tags

GET /api/agent/v1/tags

Access: Agent key · content:read

## Request

```http
GET /api/agent/v1/tags
Authorization: Bearer EXAMPLE_AGENT_KEY
```

## Response · 200 application/json

```json
{
  "tags": [
    {
      "id": "01a2639a-4c19-7196-8f17-72dbcc326587",
      "name": "Go Lang",
      "slug": "go-lang",
      "created_at": "2026-12-11T05:36:26Z",
      "updated_at": "2026-12-11T05:36:26Z"
    }
  ]
}
```

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
