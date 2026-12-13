# POST /api/admin/v1/settings/database/trial/claim

Issue a trial transfer code and invalidate the previous code. Completing the transfer requires a new database connection string.

Access: Owner session or API key with database:claim

## Request

```http
POST /api/admin/v1/settings/database/trial/claim
Authorization: Bearer EXAMPLE_API_KEY
```

## Response · 200 application/json

```json
{
  "claim": {
    "provider": "neon",
    "user_code": "EXAMPLE-CODE",
    "verification_uri": "https://example.com/verify",
    "expires_in": 600
  },
  "warning": "Claiming revokes this database's password. PocketPress will not start again until PP_POSTGRES_URL carries the claimed project's new connection string."
}
```

Documented response codes: 200, 401, 403, 409, 503

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
