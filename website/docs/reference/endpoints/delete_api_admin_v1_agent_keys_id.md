# DELETE /api/admin/v1/agent-keys/{id}

DELETE /api/admin/v1/agent-keys/{id}

Access: Owner session or API key with keys:revoke

## Request

```http
DELETE /api/admin/v1/agent-keys/{id}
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
