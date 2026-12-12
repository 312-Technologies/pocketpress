# GET /api/v1/locales

Get publishing languages and localized site settings

Access: Public when enabled, or API key · content:read

## Request

```http
GET /api/v1/locales
```

## Response · 200 application/json

```json
{
  "data": {
    "multilingual_enabled": false,
    "default_locale": "en",
    "languages": [
      {
        "code": "en",
        "label": "en",
        "direction": "auto",
        "site_title": "My Blog"
      }
    ]
  }
}
```

Documented response codes: 200

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
