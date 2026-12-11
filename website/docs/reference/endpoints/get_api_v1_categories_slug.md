# GET /api/v1/categories/{slug}

Get a category by slug

Access: Public when enabled, or API key · content:read

## Request

```http
GET /api/v1/categories/{slug}
```

## Response · 200 application/json

```json
{
  "data": {
    "id": "01a2639a-6fbc-7269-808e-731588b40d1b",
    "name": "News",
    "slug": "news",
    "description": ""
  }
}
```

## Parameters

- `slug` (path, required).

Documented response codes: 200, 404, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
