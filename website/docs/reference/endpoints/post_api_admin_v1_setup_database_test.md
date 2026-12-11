# POST /api/admin/v1/setup/database/test

POST /api/admin/v1/setup/database/test

Access: First-run setup

## Request

```http
POST /api/admin/v1/setup/database/test
Content-Type: application/json

{
  "database_driver": "sqlite"
}
```

## Response · 204 application/json

```json
No response body.
```

Documented response codes: 204

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
