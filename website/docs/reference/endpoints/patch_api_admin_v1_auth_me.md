# PATCH /api/admin/v1/auth/me

PATCH /api/admin/v1/auth/me

Access: Admin session or API key with account:write (profile only)

## Request

```http
PATCH /api/admin/v1/auth/me
Cookie: pp_session=EXAMPLE_SESSION
Content-Type: application/json

{
  "name": "Publisher"
}
```

## Response · 200 application/json

```json
{
  "user": {
    "id": "01a2639a-4755-7616-8772-fbf7c2833e26",
    "name": "Publisher",
    "email": "owner@example.com",
    "role": "owner",
    "slug": "owner",
    "bio": "",
    "website": "",
    "location": "",
    "avatar": "",
    "active": true,
    "last_login_at": null,
    "created_at": "2026-12-11T05:36:24Z"
  }
}
```

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
