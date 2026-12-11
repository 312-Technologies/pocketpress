# POST /api/admin/v1/posts/{id}/preview-token

POST /api/admin/v1/posts/{id}/preview-token

Access: Admin session

## Request

```http
POST /api/admin/v1/posts/{id}/preview-token
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 200 application/json

```json
{
  "token": "EXAMPLE_TOKEN",
  "expires_at": "2026-12-11T05:51:28Z",
  "preview_url": null
}
```

## Parameters

- `id` (path, required).

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
