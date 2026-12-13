# PUT /api/admin/v1/settings/branding

PUT /api/admin/v1/settings/branding

Access: Owner session or API key with settings:write

## Request

```http
PUT /api/admin/v1/settings/branding
Cookie: pp_session=EXAMPLE_SESSION
Content-Type: application/json

{
  "logo_id": "01a2639a-4b5c-7052-b6f5-162fe9ba1b77"
}
```

## Response · 200 application/json

```json
{
  "branding": {
    "title": "Studio Desk",
    "logo": {
      "id": "01a2639a-4b5c-7052-b6f5-162fe9ba1b77",
      "url": "/api/files/01a2639a-4b5c-7052-b6f5-162fe9ba1b77/studio-logo.png"
    }
  }
}
```

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
