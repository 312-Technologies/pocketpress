# POST /api/admin/v1/webhooks/{id}/rotate-secret

POST /api/admin/v1/webhooks/{id}/rotate-secret

Access: Owner session or API key with webhooks:write

## Request

```http
POST /api/admin/v1/webhooks/{id}/rotate-secret
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 200 application/json

```json
{
  "secret": "EXAMPLE_SECRET"
}
```

## Parameters

- `id` (path, required).

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
