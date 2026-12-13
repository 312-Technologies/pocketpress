# POST /api/admin/v1/agent-keys

POST /api/admin/v1/agent-keys

Access: Owner session or API key with keys:create (explicit subset of parent grants, no further delegation)

## Request

```http
POST /api/admin/v1/agent-keys
Cookie: pp_session=EXAMPLE_SESSION
Content-Type: application/json

{
  "name": "Copywriter"
}
```

## Response · 201 application/json

```json
{
  "key": {
    "id": "01a2639a-638a-795a-b610-06d65b74d3fd",
    "name": "Copywriter",
    "prefix": "EXAMPLE_PREFIX",
    "scopes": [
      "content:read",
      "draft:write",
      "media:read",
      "preview:read"
    ],
    "expires_at": null,
    "revoked_at": null
  },
  "token": "EXAMPLE_TOKEN"
}
```

Documented response codes: 201, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
