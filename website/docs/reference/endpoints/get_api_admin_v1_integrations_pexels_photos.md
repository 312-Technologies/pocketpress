# GET /api/admin/v1/integrations/pexels/photos

Search Pexels or omit the query for curated images

Access: Admin session or API key with media:read

## Request

```http
GET /api/admin/v1/integrations/pexels/photos?q=lake&page=1
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 200 application/json

```json
{
  "photos": [
    {
      "id": 42,
      "alt": "Lake",
      "url": "https://www.pexels.com/photo/42/",
      "photographer": "Ada",
      "src": {
        "medium": "https://images.pexels.com/photos/42/preview.jpg",
        "large2x": "https://images.pexels.com/photos/42/large.jpg"
      }
    }
  ],
  "total_results": 1
}
```

## Parameters

- `q` (query, optional).
- `page` (query, optional).

Documented response codes: 200, 400, 401, 403, 409, 502

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
