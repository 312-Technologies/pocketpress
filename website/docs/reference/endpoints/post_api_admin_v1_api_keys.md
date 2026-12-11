# POST /api/admin/v1/api-keys

POST /api/admin/v1/api-keys

Access: Owner session

## Request

```http
POST /api/admin/v1/api-keys
Cookie: pp_session=EXAMPLE_SESSION
Content-Type: application/json

{
  "name": "CI reader",
  "scopes": [
    "content:read",
    "preview:read"
  ]
}
```

## Response · 201 application/json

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
    "revoked_at": null,
    "created_at": "2026-12-11T05:36:25.436924Z"
  },
  "key": "EXAMPLE_API_KEY"
}
```

Documented response codes: 201, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
