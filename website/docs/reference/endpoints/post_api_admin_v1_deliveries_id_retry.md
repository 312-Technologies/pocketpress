# POST /api/admin/v1/deliveries/{id}/retry

POST /api/admin/v1/deliveries/{id}/retry

Access: Owner session or API key with webhooks:write

## Request

```http
POST /api/admin/v1/deliveries/{id}/retry
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 202

```text
No response body.
```

## Parameters

- `id` (path, required).

Documented response codes: 202, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
