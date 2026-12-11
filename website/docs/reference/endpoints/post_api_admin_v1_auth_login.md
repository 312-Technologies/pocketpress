# POST /api/admin/v1/auth/login

POST /api/admin/v1/auth/login

Access: Login credentials

## Request

```http
POST /api/admin/v1/auth/login
Content-Type: application/json

{
  "email": "writer@example.com",
  "password": "EXAMPLE_PASSWORD"
}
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
    "last_login_at": "2026-12-11T05:36:24.965847Z",
    "created_at": "2026-12-11T05:36:24Z"
  }
}
```

Documented response codes: 200

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
