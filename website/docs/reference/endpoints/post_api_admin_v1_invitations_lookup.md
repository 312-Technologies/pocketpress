# POST /api/admin/v1/invitations/lookup

Read the email, role and expiry for an invitation token

Access: Invitation token

## Request

```http
POST /api/admin/v1/invitations/lookup
Content-Type: application/json

{
  "token": "EXAMPLE_TOKEN"
}
```

## Response · 200 application/json

```json
{
  "invitation": {
    "email": "new-editor@example.com",
    "expires_at": "2026-12-18T05:36:33Z",
    "role": "editor"
  }
}
```

Documented response codes: 200, 400, 403, 404, 415, 429

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
