# POST /api/agent/v1/media

POST /api/agent/v1/media

Access: Agent key · media:write

## Request

```http
POST /api/agent/v1/media
Authorization: Bearer EXAMPLE_AGENT_KEY
Content-Type: multipart/form-data

file = @cover.png
```

## Response · 201 application/json

```json
{
  "media": {
    "id": "01a2639a-4b5c-7052-b6f5-162fe9ba1b77",
    "url": "/api/files/01a2639a-4b5c-7052-b6f5-162fe9ba1b77/studio-logo.png",
    "filename": "studio-logo.png",
    "mime": "image/png",
    "size": 84,
    "width": 4,
    "height": 3,
    "alt": "",
    "created_at": "2026-12-11T05:36:25.948257Z"
  }
}
```

Documented response codes: 201, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
