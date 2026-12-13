# DELETE /api/admin/v1/invitations/{id}

Revoke the link and remove the outstanding invitation

Access: Owner session or API key with invitations:write (editors only)

## Request

```http
DELETE /api/admin/v1/invitations/{id}
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 204

```text
No response body.
```

## Parameters

- `id` (path, required).

Documented response codes: 204, 401, 403, 404

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
