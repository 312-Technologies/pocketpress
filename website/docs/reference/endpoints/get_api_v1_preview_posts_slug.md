# GET /api/v1/preview/posts/{slug}

Preview a post by slug with a signed token

Access: Post or page preview token, or API key · preview:read

## Request

```http
GET /api/v1/preview/posts/{slug}?token=EXAMPLE_TOKEN&include=blocks
```

## Response · 200 application/json

```json
{
  "data": {
    "locale": "en",
    "translations": [],
    "metadata": {},
    "id": "01a2639a-4ae6-70bf-99b6-b68c4040fd28",
    "title": "Hello",
    "slug": "hello",
    "excerpt": "",
    "content_html": "<h2>Release notes</h2><p>First update.</p>",
    "cover_image": null,
    "author": {
      "id": "01a2639a-4ae5-70af-86d3-2f922af80e85",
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
    "published_at": "2026-12-11T05:36:25Z",
    "updated_at": "2026-12-11T05:36:25Z",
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
    "created_at": "2026-12-11T05:36:25Z"
  }
}
```

## Parameters

- `include` (query, optional). Include ordered Lexical rendering nodes in data.blocks.
- `slug` (path, required).
- `token` (query, optional). A signed, short-lived preview token bound to this post, from the admin preview-token endpoint.

Documented response codes: 200, 401, 404, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
