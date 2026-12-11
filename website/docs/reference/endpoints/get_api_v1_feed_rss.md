# GET /api/v1/feed.rss

RSS 2.0 feed of published posts

Access: Public when enabled, or API key · content:read

## Request

```http
GET /api/v1/feed.rss
```

## Response · 200 application/rss+xml

```xml
<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0">
  <channel>
    <title>My Blog</title>
    <link>https://example.com</link>
    <description>Posts from My Blog</description>
    <lastBuildDate>Fri, 11 Dec 2026 05:36:34 +0000</lastBuildDate>
    <item>
      <title>Newer Post</title>
      <link>https://example.com/blog/newer-post</link>
      <guid isPermaLink="false">urn:uuid:01a2639a-6bed-7ae1-a38a-4d95bc9a4ec0</guid>
      <pubDate>Fri, 11 Dec 2026 04:36:34 +0000</pubDate>
      <description>Newer excerpt.</description>
    </item>
    <item>
      <title>Older Post</title>
      <link>https://example.com/older-post</link>
      <guid isPermaLink="false">urn:uuid:01a2639a-6bec-7785-b066-cdc7d1aacba1</guid>
      <pubDate>Fri, 11 Dec 2026 03:36:34 +0000</pubDate>
      <description>Older excerpt.</description>
    </item>
  </channel>
</rss>

```

Documented response codes: 200, 404, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
