# POST /api/admin/v1/tags

POST /api/admin/v1/tags

Access: Admin session or API key with taxonomy:write

## Request

```http
POST /api/admin/v1/tags
Cookie: pp_session=EXAMPLE_SESSION
Content-Type: application/json

{
  "name": "Go Lang"
}
```

## Response · 201 application/json

```json
{
  "tag": {
    "id": "01a2639a-4c19-7196-8f17-72dbcc326587",
    "name": "Go Lang",
    "slug": "go-lang",
    "created_at": "2026-12-11T05:36:26.137104Z",
    "updated_at": "2026-12-11T05:36:26.137104Z"
  }
}
```

Documented response codes: 201, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
