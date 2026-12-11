# PATCH /api/admin/v1/settings

PATCH /api/admin/v1/settings

Access: Owner session

## Request

```http
PATCH /api/admin/v1/settings
Cookie: pp_session=EXAMPLE_SESSION
Content-Type: application/json

{
  "admin_title": "Studio Desk"
}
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
    "admin_title": "Studio Desk",
    "locale": "en",
    "timezone": "UTC",
    "default_author": null,
    "cors_origins": [],
    "public_api_enabled": true,
    "preview_url_template": null,
    "post_url_template": null,
    "page_url_template": null,
    "webhook_user_agent": "PocketPress"
  }
}
```

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
