# PUT /api/admin/v1/integrations/forms/{id}

Set team notifications and visitor confirmations independently

Access: Owner session or API key with integrations:write

## Request

```http
PUT /api/admin/v1/integrations/forms/{id}
Cookie: pp_session=EXAMPLE_SESSION
Content-Type: application/json

{
  "recipient": "team@example.org",
  "email_field": "email"
}
```

## Response · 204

```text
No response body.
```

## Parameters

- `id` (path, required).

Documented response codes: 204, 400, 401, 403, 404

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
