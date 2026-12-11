# POST /api/agent/v1/content/{id}/working-draft/preview

POST /api/agent/v1/content/{id}/working-draft/preview

Access: Agent key · preview:read

## Request

```http
POST /api/agent/v1/content/{id}/working-draft/preview
Authorization: Bearer EXAMPLE_AGENT_KEY
```

## Response · 200 application/json

```json
{
  "token": "EXAMPLE_TOKEN",
  "expires_at": "2026-12-11T05:51:36Z",
  "preview_url": null,
  "preview_api_path": "/api/v1/preview/posts/public-title?token=EXAMPLE_TOKEN"
}
```

## Parameters

- `id` (path, required).

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
