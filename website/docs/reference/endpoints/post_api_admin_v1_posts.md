# POST /api/admin/v1/posts

POST /api/admin/v1/posts

Access: Admin session or API key with draft:write

## Request

```http
POST /api/admin/v1/posts
Authorization: Bearer EXAMPLE_API_KEY
Content-Type: application/json

{
  "slug": "hello",
  "title": "Hello"
}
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
    "id": "01a2639a-4ae6-70bf-99b6-b68c4040fd28",
    "title": "Hello",
    "slug": "hello",
    "status": "draft",
    "excerpt": "",
    "featured": false,
    "author": {
      "id": "01a2639a-4ae5-70af-86d3-2f922af80e85",
      "name": "Owner",
      "slug": "owner"
    },
    "categories": [],
    "tags": [],
    "cover_image": null,
    "og_image": null,
    "scheduled_for": null,
    "published_at": null,
    "created_at": "2026-12-11T05:36:25Z",
    "updated_at": "2026-12-11T05:36:25Z",
    "custom_fields": {},
    "content_json": "{}",
    "content_html": "",
    "seo_title": "",
    "seo_description": "",
    "seo_noindex": false,
    "canonical_url": ""
  }
}
```

Documented response codes: 201, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
