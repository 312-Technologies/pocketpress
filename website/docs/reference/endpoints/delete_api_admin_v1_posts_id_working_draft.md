# DELETE /api/admin/v1/posts/{id}/working-draft

DELETE /api/admin/v1/posts/{id}/working-draft

Access: Admin session or API key with content:delete

## Request

```http
DELETE /api/admin/v1/posts/{id}/working-draft
Authorization: Bearer EXAMPLE_API_KEY
If-Match: "<current-draft-etag>"
```

## Response · 204

```text
No response body.
```

## Parameters

- `id` (path, required).
- `If-Match` (header, optional). Current working draft ETag for optimistic concurrency.

Documented response codes: 204, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
