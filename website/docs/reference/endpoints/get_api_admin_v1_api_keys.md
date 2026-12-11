# GET /api/admin/v1/api-keys

GET /api/admin/v1/api-keys

Access: Owner session

## Request

```http
GET /api/admin/v1/api-keys
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 200 application/json

```json
{
  "api_keys": [
    {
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
      "created_at": "2026-12-11T05:36:25Z"
    }
  ]
}
```

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
