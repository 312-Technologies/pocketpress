# GET /api/v1/sitemap.xml

XML sitemap of published post and page URLs

Access: Public when enabled, or API key · content:read

## Request

```http
GET /api/v1/sitemap.xml
```

## Response · 200 application/xml

```xml
<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"><url><loc>https://product.example.com/blog/live</loc><lastmod>2026-12-11T05:36:31Z</lastmod></url></urlset>
```

## Parameters

- `If-None-Match` (header, optional). A matching strong/weak ETag, comma-separated ETag list, or * returns 304.

Documented response codes: 200, 304, 404, 409, 422, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
