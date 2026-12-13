# GET /api/admin/v1/settings

Read site settings, language profiles and review policy

Access: Admin session or API key with settings:read

## Request

```http
GET /api/admin/v1/settings
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 200 application/json

```json
{
  "settings": {
    "available_locales": [
      "en"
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
    "multilingual_enabled": false,
    "locale_profiles": {}
  }
}
```

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
