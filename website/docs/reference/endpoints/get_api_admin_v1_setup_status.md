# GET /api/admin/v1/setup/status

GET /api/admin/v1/setup/status

Access: First-run setup

## Request

```http
GET /api/admin/v1/setup/status
```

## Response · 200 application/json

```json
{
  "initialized": true,
  "branding": {
    "title": "Studio Desk",
    "logo": {
      "id": "01a2639a-4b5c-7052-b6f5-162fe9ba1b77",
      "url": "/api/files/01a2639a-4b5c-7052-b6f5-162fe9ba1b77/studio-logo.png"
    }
  }
}
```

Documented response codes: 200

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
