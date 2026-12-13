# POST /api/admin/v1/invitations

Invite an owner or editor

Access: Owner session or API key with invitations:write (editors only)

## Request

```http
POST /api/admin/v1/invitations
Cookie: pp_session=EXAMPLE_SESSION
Content-Type: application/json

{
  "email": "new-editor@example.com",
  "role": "editor"
}
```

## Response · 201 application/json

```json
{
  "delivery": "manual",
  "invitation": {
    "id": "01a2639a-68c6-7b2f-a71b-28a84a4fcc47",
    "email": "new-editor@example.com",
    "role": "editor",
    "status": "pending",
    "created_at": "2026-12-11T05:36:33Z",
    "expires_at": "2026-12-18T05:36:33Z"
  },
  "invite_url": "https://press.example.com/invite?token=EXAMPLE_TOKEN"
}
```

Documented response codes: 201, 400, 401, 403, 409, 415

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
