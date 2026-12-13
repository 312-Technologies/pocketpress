# GET /api/admin/v1/posts/{id}/revisions/{revisionId}

GET /api/admin/v1/posts/{id}/revisions/{revisionId}

Access: Admin session or API key with draft:read

## Request

```http
GET /api/admin/v1/posts/{id}/revisions/{revisionId}
Authorization: Bearer EXAMPLE_API_KEY
```

## Response · 200 application/json

```json
{
  "revision": {
    "id": "01a2639a-59f2-7101-b393-358c8270a86d",
    "title": "First title",
    "excerpt": "First excerpt",
    "content_json": "{}",
    "content_html": "<p>First body</p>",
    "custom_fields": {}
  }
}
```

## Parameters

- `id` (path, required).
- `revisionId` (path, required).

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
