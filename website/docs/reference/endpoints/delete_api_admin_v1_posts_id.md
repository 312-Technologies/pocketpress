# DELETE /api/admin/v1/posts/{id}

DELETE /api/admin/v1/posts/{id}

Access: Admin session or API key with content:delete

## Request

```http
DELETE /api/admin/v1/posts/{id}
Authorization: Bearer EXAMPLE_API_KEY
```

## Response · 204

```text
No response body.
```

## Parameters

- `id` (path, required).

Documented response codes: 204, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
