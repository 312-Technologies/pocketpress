# GET /api/v1/feed.atom

Atom 1.0 feed of published posts

Access: Public when enabled, or API key · content:read

## Request

```http
GET /api/v1/feed.atom
```

## Response · 200 application/atom+xml

```xml
<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <title>My Blog</title>
  <link rel="alternate" href="https://example.com"></link>
  <link rel="self" href="https://press.example.com/api/v1/feed.atom" type="application/atom+xml"></link>
  <id>https://example.com</id>
  <updated>2026-12-11T05:36:34Z</updated>
  <entry>
    <title>Newer Post</title>
    <link rel="alternate" href="https://example.com/blog/newer-post"></link>
    <id>urn:uuid:01a2639a-6bed-7ae1-a38a-4d95bc9a4ec0</id>
    <published>2026-12-11T04:36:34Z</published>
    <updated>2026-12-11T05:36:34Z</updated>
    <author>
      <name>Owner</name>
    </author>
    <summary>Newer excerpt.</summary>
    <content type="html">&lt;p&gt;Newer body&lt;/p&gt;</content>
  </entry>
  <entry>
    <title>Older Post</title>
    <link rel="alternate" href="https://example.com/older-post"></link>
    <id>urn:uuid:01a2639a-6bec-7785-b066-cdc7d1aacba1</id>
    <published>2026-12-11T03:36:34Z</published>
    <updated>2026-12-11T05:36:34Z</updated>
    <author>
      <name>Owner</name>
    </author>
    <summary>Older excerpt.</summary>
    <content type="html">&lt;p&gt;Older body&lt;/p&gt;</content>
  </entry>
</feed>

```

Documented response codes: 200, 404, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
