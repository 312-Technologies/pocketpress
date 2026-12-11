# GET /api/v1/authors/{slug}

Get an author by slug

Access: Public when enabled, or API key · content:read

## Request

```http
GET /api/v1/authors/{slug}
```

## Response · 200 application/json

```json
{
  "data": {
    "id": "01a2639a-6b99-7874-8787-216889b68c72",
    "name": "Owner",
    "slug": "yunus",
    "bio": "Writes about tiny blogs.",
    "website": "https://example.com",
    "location": "Berlin",
    "avatar": null
  }
}
```

## Parameters

- `slug` (path, required).

Documented response codes: 200, 404, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
