# GET /api/admin/v1/backups

GET /api/admin/v1/backups

Access: Owner session or API key with backups:read

## Request

```http
GET /api/admin/v1/backups
Authorization: Bearer EXAMPLE_API_KEY
```

## Response · 200 application/json

```json
{
  "archives": [
    {
      "name": "pocketpress-backup-20261201-120000-example.zip",
      "created_at": "2026-12-01T12:00:00Z",
      "size": 8452
    }
  ],
  "can_create": true
}
```

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
