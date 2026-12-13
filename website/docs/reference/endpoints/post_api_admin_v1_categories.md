# POST /api/admin/v1/categories

POST /api/admin/v1/categories

Access: Admin session or API key with taxonomy:write

## Request

```http
POST /api/admin/v1/categories
Cookie: pp_session=EXAMPLE_SESSION
Content-Type: application/json

{
  "name": "Big News"
}
```

## Response · 201 application/json

```json
{
  "category": {
    "id": "01a2639a-4bd8-7e0d-a05d-c71c653538c3",
    "name": "Big News",
    "slug": "big-news",
    "description": "",
    "created_at": "2026-12-11T05:36:26.072921Z",
    "updated_at": "2026-12-11T05:36:26.072921Z"
  }
}
```

Documented response codes: 201, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
