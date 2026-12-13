# PUT /api/admin/v1/integrations/smtp

Configure the form email provider

Access: Owner session or API key with integrations:write

## Request

```http
PUT /api/admin/v1/integrations/smtp
Cookie: pp_session=EXAMPLE_SESSION
Content-Type: application/json

{
  "provider": "plunk",
  "from": "forms@example.org",
  "base_url": "https://api.example.org",
  "token": "sk_EXAMPLE"
}
```

## Response · 204

```text
No response body.
```

Documented response codes: 204, 400, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
