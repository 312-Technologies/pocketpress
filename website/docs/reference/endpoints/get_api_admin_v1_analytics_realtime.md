# GET /api/admin/v1/analytics/realtime

Count visitors active in the last five minutes

Access: Admin session or API key with analytics:read

## Request

```http
GET /api/admin/v1/analytics/realtime?path=%2Fblog%2Fhello
Authorization: Bearer EXAMPLE_API_KEY
```

## Response · 200 application/json

```json
{
  "online": 1
}
```

Use the same panel keys as overview. The time window is always five minutes.

## Parameters

- `path` (query, optional). Normalized page path, such as /blog/hello. Use the exact panel key.
- `referrer` (query, optional). Referring hostname or Direct. Use the exact panel key.
- `country` (query, optional). Two-letter country code or Unknown. Use the exact panel key.
- `device` (query, optional). Desktop, Mobile or Tablet. Use the exact panel key.
- `browser` (query, optional). Browser family, such as Chrome. Use the exact panel key.
- `os` (query, optional). Operating system, such as Android. Use the exact panel key.
- `content` (query, optional). Published content ID. Use the exact panel key.
- `kind` (query, optional). Content type, post or page. Use the exact panel key.
- `language` (query, optional). Published entry locale, such as en. Use the exact panel key.

Documented response codes: 200, 500, 401

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
