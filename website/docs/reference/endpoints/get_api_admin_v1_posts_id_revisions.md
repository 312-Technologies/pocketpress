# GET /api/admin/v1/posts/{id}/revisions

GET /api/admin/v1/posts/{id}/revisions

Access: Admin session or API key with draft:read

## Request

```http
GET /api/admin/v1/posts/{id}/revisions
Authorization: Bearer EXAMPLE_API_KEY
```

## Response · 200 application/json

```json
{
  "revisions": [
    {
      "id": "01a2639a-59f3-740f-bb8a-bea362cb396c",
      "title": "Second title",
      "editor_name": "Editor",
      "created_at": "2026-12-11T05:36:29Z"
    },
    {
      "id": "01a2639a-59f2-7101-b393-358c8270a86d",
      "title": "First title",
      "editor_name": "Owner",
      "created_at": "2026-12-11T05:36:29Z"
    }
  ]
}
```

## Parameters

- `id` (path, required).

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
