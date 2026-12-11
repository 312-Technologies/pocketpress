# GET /api/v1/pages/{slug}

Get a published standalone page by slug

Access: Public when enabled, or API key · content:read

## Request

```http
GET /api/v1/pages/{slug}?include=blocks
```

## Response · 200 application/json

```json
{
  "data": {
    "locale": "en",
    "translations": [],
    "metadata": {},
    "id": "01a2639a-6323-7b90-ab37-5c5a8d5e65de",
    "title": "Confirmation",
    "slug": "confirmation",
    "excerpt": "",
    "content_html": "<h2>Release notes</h2><p>First update.</p>",
    "cover_image": null,
    "author": {
      "id": "01a2639a-6321-7bf2-9ffe-6134faa2cce2",
      "name": "Owner",
      "slug": "owner",
      "bio": null,
      "website": null,
      "location": null,
      "avatar": null
    },
    "categories": [],
    "tags": [],
    "featured": false,
    "seo": {
      "title": null,
      "description": null,
      "canonical_url": null,
      "og_image_url": null,
      "noindex": true
    },
    "published_at": "2026-12-11T05:35:32Z",
    "updated_at": "2026-12-11T05:36:32Z",
    "blocks": [
      {
        "type": "heading",
        "tag": "h2",
        "version": 1,
        "children": [
          {
            "type": "text",
            "version": 1,
            "format": 0,
            "text": "Release notes"
          }
        ]
      },
      {
        "type": "paragraph",
        "version": 1,
        "children": [
          {
            "type": "text",
            "version": 1,
            "format": 0,
            "text": "First update."
          }
        ]
      }
    ],
    "content_text": "Release notes\n\nFirst update.",
    "kind": "page",
    "created_at": "2026-12-11T05:35:32Z"
  }
}
```

## Parameters

- `include` (query, optional). Include ordered Lexical rendering nodes in data.blocks.
- `slug` (path, required).
- `If-None-Match` (header, optional).

Documented response codes: 200, 304, 404, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
