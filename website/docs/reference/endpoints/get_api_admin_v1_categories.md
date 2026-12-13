# GET /api/admin/v1/categories

GET /api/admin/v1/categories

Access: Admin session or API key with taxonomy:read

## Request

```http
GET /api/admin/v1/categories
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 200 application/json

```json
{
  "categories": []
}
```

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
