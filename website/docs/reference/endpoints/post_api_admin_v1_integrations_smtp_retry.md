# POST /api/admin/v1/integrations/smtp/retry

Requeue deliveries that exhausted their retries

Access: Owner session or API key with integrations:write

## Request

```http
POST /api/admin/v1/integrations/smtp/retry
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 204

```text
No response body.
```

Documented response codes: 204, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
