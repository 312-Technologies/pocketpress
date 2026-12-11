# GET /api/v1/feed.xml

RSS 2.0 feed of the latest published posts

Access: Public when enabled, or API key · content:read

## Request

```http
GET /api/v1/feed.xml
```

## Response · 200 application/rss+xml

```xml
<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0"><channel><title>My Blog</title><link>https://example.com</link><description>Latest posts from My Blog</description><language>en</language><lastBuildDate>Fri, 11 Dec 2026 05:36:31 +0000</lastBuildDate><item><title>live</title><link>https://product.example.com/blog/live</link><description></description><guid isPermaLink="false">urn:uuid:01a2639a-62b0-7e2c-99d4-47f8c6496fbb</guid><pubDate>Fri, 11 Dec 2026 04:36:31 +0000</pubDate><creator xmlns="http://purl.org/dc/elements/1.1/">Owner</creator></item></channel></rss>
```

## Parameters

- `limit` (query, optional). Latest entries to return; defaults to 20, capped at 100. Invalid/non-positive values use 20.
- `If-None-Match` (header, optional). A matching strong/weak ETag, comma-separated ETag list, or * returns 304.

Documented response codes: 200, 304, 404, 409, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
