# POST /api/admin/v1/posts/{id}/working-draft/preview-token

POST /api/admin/v1/posts/{id}/working-draft/preview-token

Access: Admin session or API key with preview:read + draft:read

## Request

```http
POST /api/admin/v1/posts/{id}/working-draft/preview-token
Authorization: Bearer EXAMPLE_API_KEY
```

## Response · 200 application/json

```json
{
  "token": "EXAMPLE_TOKEN",
  "expires_at": "2026-12-11T05:51:32Z",
  "preview_url": null,
  "preview_api_path": "/api/v1/preview/posts/campaign?token=EXAMPLE_TOKEN"
}
```

## Parameters

- `id` (path, required).

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
