# DELETE /api/admin/v1/categories/{id}

DELETE /api/admin/v1/categories/{id}

Access: Admin session or API key with taxonomy:write

## Request

```http
DELETE /api/admin/v1/categories/{id}
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 204

```text
No response body.
```

## Parameters

- `id` (path, required).

Documented response codes: 204, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
