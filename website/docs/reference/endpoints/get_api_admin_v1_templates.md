# GET /api/admin/v1/templates

List post and page templates. Filter the returned templates by kind.

Access: Admin session or API key with templates:read

## Request

```http
GET /api/admin/v1/templates
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 200 application/json

```json
{
  "templates": [
    {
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
  ]
}
```

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
