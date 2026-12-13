# PUT /api/admin/v1/analytics/settings

Replace Analytics settings as the site owner

Access: Owner session or API key with analytics:write

## Request

```http
PUT /api/admin/v1/analytics/settings
Authorization: Bearer EXAMPLE_API_KEY
Content-Type: application/json

{
  "enabled": true,
  "origin": "https://example.com",
  "country_header": false
}
```

## Response · 200 application/json

```json
{
  "settings": {
    "enabled": true,
    "origin": "https://example.com",
    "country_header": false
  },
  "last_view": 0,
  "proxy_configured": false
}
```

Send all three values. Omitted values reset to false or an empty string. Preserve origin while disabling to keep reports on the same site.

Documented response codes: 200, 400, 403, 500, 401

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
