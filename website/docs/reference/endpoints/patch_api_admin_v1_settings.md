# PATCH /api/admin/v1/settings

Update site settings, publishing languages or review policy

Access: Owner session or API key with settings:write

## Request

```http
PATCH /api/admin/v1/settings
Cookie: pp_session=EXAMPLE_SESSION
Content-Type: application/json

{
  "locale": "en",
  "available_locales": [
    "en",
    "tr"
  ],
  "multilingual_enabled": true,
  "locale_profiles": {
    "en": {
      "label": "English",
      "direction": "ltr"
    },
    "tr": {
      "label": "Türkçe",
      "site_title": "Günlük",
      "direction": "ltr"
    }
  },
  "require_review_before_publish": false
}
```

## Response · 200 application/json

```json
{
  "settings": {
    "available_locales": [
      "en",
      "tr"
    ],
    "require_review_before_publish": false,
    "site_name": "My Blog",
    "site_url": "https://example.com",
    "admin_title": "PocketPress",
    "locale": "en",
    "timezone": "UTC",
    "default_author": null,
    "cors_origins": [],
    "public_api_enabled": true,
    "preview_url_template": null,
    "post_url_template": null,
    "page_url_template": null,
    "webhook_user_agent": "PocketPress",
    "multilingual_enabled": true,
    "locale_profiles": {
      "en": {
        "label": "English",
        "direction": "ltr"
      },
      "tr": {
        "label": "Türkçe",
        "site_title": "Günlük",
        "direction": "ltr"
      }
    }
  }
}
```

Documented response codes: 200, 401, 403, 400

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
