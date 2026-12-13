# POST /api/admin/v1/templates/{id}/create-post

Create a draft of the template’s kind, including standalone pages

Access: Admin session or API key with draft:write + templates:read

## Request

```http
POST /api/admin/v1/templates/{id}/create-post
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 201 application/json

```json
{
  "post": {
    "translation_group": null,
    "translations": [],
    "metadata": {},
    "locale": "en",
    "review_status": "none",
    "review_note": "",
    "reviewed_by": null,
    "reviewed_at": null,
    "submitted_for_review_at": null,
    "id": "01a2639a-5a3a-740b-aa25-fac0264138ba",
    "title": "Changelog entry",
    "slug": "changelog-entry",
    "status": "draft",
    "excerpt": "What shipped this month.",
    "featured": true,
    "author": {
      "id": "01a2639a-5a34-75c8-a8bb-7d472a445479",
      "name": "Owner",
      "slug": "owner"
    },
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
    "cover_image": null,
    "og_image": null,
    "scheduled_for": null,
    "published_at": null,
    "created_at": "2026-12-11T05:36:29Z",
    "updated_at": "2026-12-11T05:36:29Z",
    "custom_fields": {},
    "content_json": "{}",
    "content_html": "<p>Highlights</p>",
    "seo_title": "Changelog SEO",
    "seo_description": "",
    "seo_noindex": false,
    "canonical_url": ""
  }
}
```

## Parameters

- `id` (path, required).

Documented response codes: 201, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
