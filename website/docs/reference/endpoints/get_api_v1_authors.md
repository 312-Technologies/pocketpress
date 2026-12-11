# GET /api/v1/authors

List active authors

Access: Public when enabled, or API key · content:read

## Request

```http
GET /api/v1/authors?page=1&per_page=20
```

## Response · 200 application/json

```json
{
  "data": [
    {
      "id": "01a2639a-6b99-7874-8787-216889b68c72",
      "name": "Owner",
      "slug": "yunus",
      "bio": "Writes about tiny blogs.",
      "website": "https://example.com",
      "location": "Berlin",
      "avatar": null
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
