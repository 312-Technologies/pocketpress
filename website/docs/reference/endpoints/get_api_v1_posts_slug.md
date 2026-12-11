# GET /api/v1/posts/{slug}

Get a published post by slug

Access: Public when enabled, or API key · content:read

## Request

```http
GET /api/v1/posts/{slug}?include=blocks
```

## Response · 200 application/json

```json
{
  "data": {
    "locale": "en",
    "translations": [],
    "metadata": {
      "flags": [
        "a",
        "b"
      ],
      "hero": "shipped"
    },
    "id": "01a2639a-556b-7670-9929-f73453fca443",
    "title": "Meta Post",
    "slug": "meta-post",
    "excerpt": "",
    "content_html": "<h2>Release notes</h2><p>First update.</p>",
    "cover_image": null,
    "author": {
      "id": "01a2639a-556a-78f4-b800-7c5fad605375",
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
      "og_image_url": null
    },
    "published_at": "2026-12-11T05:35:28Z",
    "updated_at": "2026-12-11T05:36:28Z",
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
    "kind": "post",
    "created_at": "2026-12-11T05:35:28Z"
  }
}
```

## Parameters

- `include` (query, optional). Include ordered Lexical rendering nodes in data.blocks.
- `slug` (path, required).
- `If-None-Match` (header, optional). A previously-returned ETag. When it still matches, the server returns 304 with an empty body.

Documented response codes: 200, 304, 404, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
