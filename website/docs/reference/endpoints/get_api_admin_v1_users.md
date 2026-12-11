# GET /api/admin/v1/users

GET /api/admin/v1/users

Access: Owner session

## Request

```http
GET /api/admin/v1/users
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 200 application/json

```json
{
  "users": [
    {
      "id": "01a2639a-5d87-75df-9493-3bae6216b7fe",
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
      "created_at": "2026-12-11T05:36:30Z"
    }
  ]
}
```

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
