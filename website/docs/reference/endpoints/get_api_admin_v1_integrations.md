# GET /api/admin/v1/integrations

Read connection settings, notification rules and active storage without credentials

Access: Owner session or API key with integrations:read

## Request

```http
GET /api/admin/v1/integrations
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 200 application/json

```json
{
  "settings": {
    "smtp": {
      "provider": "plunk",
      "from": "forms@example.org",
      "base_url": "https://api.example.org"
    },
    "system_from": "",
    "pexels": false,
    "unsplash": false,
    "failed": 0,
    "rules": {}
  },
  "storage": {
    "driver": "local",
    "available": true,
    "max_upload_mb": 10
  }
}
```

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
