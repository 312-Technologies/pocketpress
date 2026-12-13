# GET /api/admin/v1/settings/database

Read the current database engine and optional trial status without contacting the provider

Access: Owner session or API key with database:read

## Request

```http
GET /api/admin/v1/settings/database
Authorization: Bearer EXAMPLE_API_KEY
```

## Response · 200 application/json

```json
{
  "database": {
    "driver": "sqlite"
  }
}
```

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
