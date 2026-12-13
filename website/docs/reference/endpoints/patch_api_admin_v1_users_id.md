# PATCH /api/admin/v1/users/{id}

PATCH /api/admin/v1/users/{id}

Access: Owner session or API key with users:write (editors only)

## Request

```http
PATCH /api/admin/v1/users/{id}
Authorization: Bearer EXAMPLE_API_KEY
Content-Type: application/json

{
  "active": false
}
```

## Response · 200 application/json

```json
{
  "user": {
    "id": "01a2639a-4ebe-7dd6-9917-e792718b0850",
    "name": "Ed Writer",
    "email": "editor@example.com",
    "role": "editor",
    "slug": "ed-writer",
    "bio": "",
    "website": "",
    "location": "",
    "avatar": "",
    "active": false,
    "last_login_at": null,
    "created_at": "2026-12-11T05:36:26Z"
  }
}
```

## Parameters

- `id` (path, required).

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
