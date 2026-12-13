# POST /api/admin/v1/api-keys/{id}/revoke

POST /api/admin/v1/api-keys/{id}/revoke

Access: Owner session or API key with keys:revoke

## Request

```http
POST /api/admin/v1/api-keys/{id}/revoke
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 200 application/json

```json
{
  "api_key": {
    "id": "01a2639a-495c-7e15-8cff-ce884dd95e45",
    "name": "CI reader",
    "prefix": "EXAMPLE_PREFIX",
    "scopes": [
      "content:read",
      "preview:read"
    ],
    "expires_at": null,
    "last_used_at": null,
    "revoked_at": "2026-12-11T05:36:25Z",
    "created_at": "2026-12-11T05:36:25Z"
  }
}
```

## Parameters

- `id` (path, required).

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
