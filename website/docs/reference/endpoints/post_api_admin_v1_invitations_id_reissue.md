# POST /api/admin/v1/invitations/{id}/reissue

Replace an outstanding invitation link and reset its seven-day expiry

Access: Owner session or API key with invitations:write (editors only)

## Request

```http
POST /api/admin/v1/invitations/{id}/reissue
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 200 application/json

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

## Parameters

- `id` (path, required).

Documented response codes: 200, 401, 403, 404

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
