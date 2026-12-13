# POST /api/admin/v1/posts/{id}/archive

POST /api/admin/v1/posts/{id}/archive

Access: Admin session or API key with content:publish

## Request

```http
POST /api/admin/v1/posts/{id}/archive
Authorization: Bearer EXAMPLE_API_KEY
```

## Response · 200 application/json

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
    "id": "01a2639a-55a1-7abe-a046-c366c5b19862",
    "title": "Pub archived",
    "slug": "pub-c",
    "status": "archived",
    "excerpt": "",
    "featured": false,
    "author": {
      "id": "01a2639a-559d-7b23-abd3-1c745b1d2ca4",
      "name": "Owner",
      "slug": "owner"
    },
    "categories": [],
    "tags": [],
    "cover_image": null,
    "og_image": null,
    "scheduled_for": null,
    "published_at": null,
    "created_at": "2026-12-11T05:36:28Z",
    "updated_at": "2026-12-11T05:36:28Z",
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

## Parameters

- `id` (path, required).

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
