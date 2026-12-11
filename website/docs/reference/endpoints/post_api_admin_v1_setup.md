# POST /api/admin/v1/setup

POST /api/admin/v1/setup

Access: First-run setup

## Request

```http
POST /api/admin/v1/setup
Content-Type: application/json

{
  "owner_email": "owner@example.com",
  "owner_name": "Owner",
  "password": "EXAMPLE_PASSWORD",
  "site_name": "My Blog",
  "site_url": "https://example.com",
  "timezone": "UTC",
  "database_setup_token": "EXAMPLE_SETUP_TOKEN"
}
```

## Response · 201 application/json

```json
{
  "user": {
    "id": "01a2639a-4755-7616-8772-fbf7c2833e26",
    "name": "Owner",
    "email": "owner@example.com",
    "role": "owner",
    "slug": "owner",
    "bio": "",
    "website": "",
    "location": "",
    "avatar": "",
    "active": true,
    "last_login_at": null,
    "created_at": "2026-12-11T05:36:24.917399Z"
  }
}
```

Documented response codes: 201

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
