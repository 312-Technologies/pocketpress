# POST /api/admin/v1/invitations/accept

Exchange an invitation for a new account and admin session

Access: Invitation token

## Request

```http
POST /api/admin/v1/invitations/accept
Content-Type: application/json

{
  "name": "Editor",
  "password": "EXAMPLE_PASSWORD",
  "token": "EXAMPLE_TOKEN"
}
```

## Response · 201 application/json

```json
{
  "user": {
    "id": "01a2639a-68df-792b-8ecf-bb5226eceb17",
    "name": "Editor",
    "email": "new-editor@example.com",
    "role": "editor",
    "slug": "01a2639a-68df-792b-8ecf-bb5226eceb17",
    "bio": "",
    "website": "",
    "location": "",
    "avatar": "",
    "active": true,
    "last_login_at": "2026-12-11T05:36:33.503522Z",
    "created_at": "2026-12-11T05:36:33.503601Z"
  }
}
```

Documented response codes: 201, 400, 403, 404, 415, 429

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
