# GET /api/v1/categories

List all categories

Access: Public when enabled, or API key · content:read

## Request

```http
GET /api/v1/categories?page=1&per_page=20
```

## Response · 200 application/json

```json
{
  "data": [
    {
      "id": "01a2639a-6fbc-7269-808e-731588b40d1b",
      "name": "News",
      "slug": "news",
      "description": ""
    }
  ],
  "meta": {
    "page": 1,
    "per_page": 20,
    "total_items": 1,
    "total_pages": 1
  }
}
```

## Parameters

- `page` (query, optional). 1-based page number. Defaults to 1; invalid/non-positive values fall back to 1.
- `per_page` (query, optional). Page size. Defaults to 20; capped at 100 (larger values are silently clamped).

Documented response codes: 200, 404, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
