# POST /api/admin/v1/webhooks/{id}/test

POST /api/admin/v1/webhooks/{id}/test

Access: Owner session or API key with webhooks:write

## Request

```http
POST /api/admin/v1/webhooks/{id}/test
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 202 application/json

```json
{
  "delivery_id": "01a2639a-61f3-78f1-8785-3d7395c755e5"
}
```

## Parameters

- `id` (path, required).

Documented response codes: 202, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
