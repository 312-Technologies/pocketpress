# POST /api/admin/v1/posts/{id}/review/publish

POST /api/admin/v1/posts/{id}/review/publish

Access: Admin session or API key with content:publish + content:review

## Request

```http
POST /api/admin/v1/posts/{id}/review/publish
Authorization: Bearer EXAMPLE_API_KEY
Content-Type: application/json

{
  "note": "",
  "review_id": "01a2639a-6390-702a-9eb1-d3cfd48e3646"
}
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
    "id": "01a2639a-638b-7add-9f1e-5c4f54d81493",
    "title": "post under review",
    "slug": "post-under-review",
    "status": "published",
    "excerpt": "Last-minute change",
    "featured": false,
    "author": {
      "id": "01a2639a-635a-7f1f-a861-0f3179bce78d",
      "name": "Owner",
      "slug": "owner"
    },
    "categories": [],
    "tags": [],
    "cover_image": null,
    "og_image": null,
    "scheduled_for": null,
    "published_at": "2026-12-11T05:36:32Z",
    "created_at": "2026-12-11T05:36:32Z",
    "updated_at": "2026-12-11T05:36:32Z",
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
