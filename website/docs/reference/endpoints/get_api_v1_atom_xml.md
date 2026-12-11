# GET /api/v1/atom.xml

Atom feed of the latest published posts

Access: Public when enabled, or API key · content:read

## Request

```http
GET /api/v1/atom.xml
```

## Response · 200 application/atom+xml

```xml
<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom"><id>https://example.com</id><title>My Blog</title><updated>2026-12-11T05:36:31Z</updated><author><name>My Blog</name></author><link rel="alternate" href="https://example.com"></link><entry><id>urn:uuid:01a2639a-62b0-7e2c-99d4-47f8c6496fbb</id><title>live</title><link rel="alternate" href="https://product.example.com/blog/live"></link><published>2026-12-11T04:36:31Z</published><updated>2026-12-11T05:36:31Z</updated><summary type="text"></summary><author><name>Owner</name></author></entry></feed>
```

## Parameters

- `limit` (query, optional). Latest entries to return; defaults to 20, capped at 100. Invalid/non-positive values use 20.
- `If-None-Match` (header, optional). A matching strong/weak ETag, comma-separated ETag list, or * returns 304.

Documented response codes: 200, 304, 404, 409, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
