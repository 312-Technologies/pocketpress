# PUT /api/admin/v1/integrations/pexels

Validate and save a Pexels API key

Access: Owner session or API key with integrations:write

## Request

```http
PUT /api/admin/v1/integrations/pexels
Cookie: pp_session=EXAMPLE_SESSION
Content-Type: application/json

{
  "token": "EXAMPLE_PEXELS_KEY"
}
```

## Response · 204

```text
No response body.
```

Documented response codes: 204, 400, 401, 403, 502

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
