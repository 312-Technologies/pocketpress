# POST /api/admin/v1/templates

Create a post or page template. Only owners can include field_group.

Access: Admin session. Including field_group requires an owner session. or API key with draft:read + templates:write

## Request

```http
POST /api/admin/v1/templates
Cookie: pp_session=EXAMPLE_SESSION
Content-Type: application/json

{
  "categories": [
    "01a2639a-5a35-7557-8d41-45b9e3346d90"
  ],
  "content_html": "<p>Highlights</p>",
  "description": "Monthly changelog starter",
  "excerpt": "What shipped this month.",
  "featured": true,
  "name": "Changelog",
  "seo_title": "Changelog SEO",
  "tags": [
    "01a2639a-5a36-7226-9b6d-6b4b92924a4a"
  ],
  "title": "Changelog entry",
  "kind": "post",
  "field_group": {
    "category_ids": [
      "01a2639a-5a35-7557-8d41-45b9e3346d90"
    ],
    "fields": [
      {
        "key": "version",
        "label": "Version",
        "type": "text",
        "required": false
      }
    ]
  }
}
```

## Response · 201 application/json

```json
{
  "template": {
    "id": "01a2639a-5a37-755b-a03f-e90ea3d4367c",
    "name": "Changelog",
    "description": "Monthly changelog starter",
    "title": "Changelog entry",
    "excerpt": "What shipped this month.",
    "content_json": "{}",
    "content_html": "<p>Highlights</p>",
    "cover_image": null,
    "categories": [
      {
        "id": "01a2639a-5a35-7557-8d41-45b9e3346d90",
        "name": "News",
        "slug": "news"
      }
    ],
    "tags": [
      {
        "id": "01a2639a-5a36-7226-9b6d-6b4b92924a4a",
        "name": "Release",
        "slug": "release"
      }
    ],
    "featured": true,
    "seo_title": "Changelog SEO",
    "seo_description": "",
    "canonical_url": "",
    "og_image": null,
    "locale": "en",
    "created_by": "01a2639a-5a34-75c8-a8bb-7d472a445479",
    "created_at": "2026-12-11T05:36:29Z",
    "updated_at": "2026-12-11T05:36:29Z",
    "kind": "post"
  }
}
```

Documented response codes: 201, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
