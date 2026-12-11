# GET /api/v1/preview/pages/{slug}

Preview a standalone page with a signed token

Access: Post or page preview token, or API key · preview:read

## Request

```http
GET /api/v1/preview/pages/{slug}?token=EXAMPLE_TOKEN&include=blocks
```

## Response · 200 application/json

```json
{
  "data": {
    "locale": "en",
    "translations": [],
    "metadata": {},
    "id": "01a2639a-6457-76a7-a1cc-041eb4bb970f",
    "title": "page",
    "slug": "page",
    "excerpt": "",
    "content_html": "<h2>Release notes</h2><p>First update.</p>",
    "cover_image": null,
    "author": {
      "id": "01a2639a-6449-794a-a13f-e3eebba9cf2d",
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
    "published_at": null,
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
    "created_at": "2026-12-11T05:36:32Z"
  }
}
```

## Parameters

- `include` (query, optional). Include ordered Lexical rendering nodes in data.blocks.
- `slug` (path, required).
- `token` (query, optional).

Documented response codes: 200, 401, 404, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
