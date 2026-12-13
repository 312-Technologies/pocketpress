# GET /api/admin/v1/invitations

List pending and expired invitations as an owner

Access: Owner session or API key with users:read

## Request

```http
GET /api/admin/v1/invitations
Authorization: Bearer EXAMPLE_API_KEY
```

## Response · 200 application/json

```json
{
  "invitations": [
    {
      "id": "01a2639a-68c6-7b2f-a71b-28a84a4fcc47",
      "email": "new-editor@example.com",
      "role": "editor",
      "status": "pending",
      "created_at": "2026-12-11T05:36:33Z",
      "expires_at": "2026-12-18T05:36:33Z"
    }
  ],
  "smtp_configured": false
}
```

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
