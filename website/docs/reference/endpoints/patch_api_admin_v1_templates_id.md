# PATCH /api/admin/v1/templates/{id}

Edit template content or field rules without changing its kind

Access: Admin session or API key with templates:write

## Request

```http
PATCH /api/admin/v1/templates/{id}
Cookie: pp_session=EXAMPLE_SESSION
Content-Type: application/json

{
  "name": "Release notes"
}
```

## Response · 200 application/json

```json
{
  "template": {
    "id": "01a2639a-5a37-755b-a03f-e90ea3d4367c",
    "name": "Release notes",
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

## Parameters

- `id` (path, required).

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
