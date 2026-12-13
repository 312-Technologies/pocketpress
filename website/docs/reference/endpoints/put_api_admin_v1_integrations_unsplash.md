# PUT /api/admin/v1/integrations/unsplash

Validate and save an Unsplash access key

Access: Owner session or API key with integrations:write

## Request

```http
PUT /api/admin/v1/integrations/unsplash
Cookie: pp_session=EXAMPLE_SESSION
Content-Type: application/json

{
  "token": "EXAMPLE_UNSPLASH_KEY"
}
```

## Response · 204

```text
No response body.
```

Documented response codes: 204, 400, 401, 403, 502

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
