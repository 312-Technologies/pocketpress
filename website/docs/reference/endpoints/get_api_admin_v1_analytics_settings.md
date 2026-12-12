# GET /api/admin/v1/analytics/settings

Read Analytics settings and last activity

Access: Admin session

## Request

```http
GET /api/admin/v1/analytics/settings
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 200 application/json

```json
{
  "settings": {
    "enabled": true,
    "origin": "https://example.com",
    "country_header": false
  },
  "last_view": 1797076800000,
  "proxy_configured": false
}
```

A zero last_view means no views for this origin.

Documented response codes: 200, 500, 401

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
