# POST /api/admin/v1/posts/{id}/approve-review

POST /api/admin/v1/posts/{id}/approve-review

Access: Admin session or API key with content:review

## Request

```http
POST /api/admin/v1/posts/{id}/approve-review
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
    "review_status": "approved",
    "review_note": "",
    "reviewed_by": "01a2639a-5883-7b6d-a176-a563e2daf62d",
    "reviewed_at": "2026-12-11T05:36:29Z",
    "submitted_for_review_at": "2026-12-11T05:36:29Z",
    "id": "01a2639a-5884-78e9-9de0-25e678560e73",
    "title": "Review me",
    "slug": "review-me",
    "status": "draft",
    "excerpt": "",
    "featured": false,
    "author": {
      "id": "01a2639a-5883-7b6d-a176-a563e2daf62d",
      "name": "Owner",
      "slug": "owner"
    },
    "categories": [],
    "tags": [],
    "cover_image": null,
    "og_image": null,
    "scheduled_for": null,
    "published_at": null,
    "created_at": "2026-12-11T05:36:29Z",
    "updated_at": "2026-12-11T05:36:29Z",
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
