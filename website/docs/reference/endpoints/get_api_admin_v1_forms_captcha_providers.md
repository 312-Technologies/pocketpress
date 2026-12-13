# GET /api/admin/v1/forms/captcha-providers

List configured CAPTCHA providers and their public widget keys

Access: Admin session or API key with forms:read

## Request

```http
GET /api/admin/v1/forms/captcha-providers
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 200 application/json

```json
{
  "providers": [
    {
      "provider": "turnstile",
      "site_key": "EXAMPLE_SITE_KEY"
    }
  ]
}
```

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
