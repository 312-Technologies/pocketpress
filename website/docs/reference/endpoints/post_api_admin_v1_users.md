# POST /api/admin/v1/users

POST /api/admin/v1/users

Access: Owner session or API key with users:write (editors only)

## Request

```http
POST /api/admin/v1/users
Authorization: Bearer EXAMPLE_API_KEY
Content-Type: application/json

{
  "email": "writer@example.com",
  "name": "Writer",
  "password": "EXAMPLE_PASSWORD",
  "role": "editor"
}
```

## Response · 201 application/json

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
    "last_login_at": null,
    "created_at": "2026-12-11T05:36:24.942613Z"
  }
}
```

Documented response codes: 201, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
