# GET /api/admin/v1/integrations/unsplash/photos

Search Unsplash or omit the query for recent photos

Access: Admin session or API key with media:read

## Request

```http
GET /api/admin/v1/integrations/unsplash/photos?q=lake&page=1
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 200 application/json

```json
{
  "photos": [
    {
      "id": "aX-24",
      "alt": "Lake",
      "url": "https://unsplash.com/@ada?utm_source=pocketpress&utm_medium=referral",
      "photographer": "Ada",
      "src": {
        "medium": "https://images.unsplash.com/photo-example?ixid=sample&w=400"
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
