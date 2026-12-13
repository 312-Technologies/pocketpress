# GET /api/admin/v1/agent-keys

GET /api/admin/v1/agent-keys

Access: Owner session or API key with keys:read

## Request

```http
GET /api/admin/v1/agent-keys
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 200 application/json

```json
{
  "keys": [
    {
      "id": "01a2639a-734c-7d52-8d2c-96e5259b3a9b",
      "name": "Editorial agent",
      "prefix": "EXAMPLE_PREFIX",
      "scopes": [
        "content:read",
        "draft:write",
        "media:read",
        "preview:read"
      ],
      "expires_at": null,
      "revoked_at": null
    }
  ]
}
```

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
