# GET /api/admin/v1/auth/me

GET /api/admin/v1/auth/me

Access: Admin session or API key with account:read

## Request

```http
GET /api/admin/v1/auth/me
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 200 application/json

```json
{
  "user": {
    "id": "01a2639a-476e-795a-b386-02e87004cf98",
    "name": "Writer",
    "email": "writer@example.com",
    "role": "editor",
    "slug": "writer",
    "bio": "",
    "website": "",
    "location": "",
    "avatar": "",
    "active": true,
    "last_login_at": "2026-12-11T05:36:24Z",
    "created_at": "2026-12-11T05:36:24Z"
  }
}
```

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
