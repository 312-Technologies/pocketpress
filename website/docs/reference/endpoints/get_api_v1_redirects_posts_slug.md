# GET /api/v1/redirects/posts/{slug}

Resolve a former public slug to the entry's current slug

Access: Public when enabled, or API key · content:read

## Request

```http
GET /api/v1/redirects/posts/{slug}
```

## Response · 200 application/json

```json
{
  "data": {
    "from_slug": "post-one",
    "status": 301,
    "to_slug": "post-three"
  }
}
```

## Parameters

- `collection` (path, required).
- `slug` (path, required).

Documented response codes: 200, 404, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
