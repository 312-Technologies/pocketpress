# GET /api/v1/tags/{slug}

Get a tag by slug

Access: Public when enabled, or API key · content:read

## Request

```http
GET /api/v1/tags/{slug}
```

## Response · 200 application/json

```json
{
  "data": {
    "id": "01a2639a-6fbc-7a4c-bb49-be2e8102ad7e",
    "name": "Go",
    "slug": "go"
  }
}
```

## Parameters

- `slug` (path, required).

Documented response codes: 200, 404, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
