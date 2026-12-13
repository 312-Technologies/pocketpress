# POST /api/admin/v1/posts/{id}/schedule

POST /api/admin/v1/posts/{id}/schedule

Access: Admin session or API key with content:publish

## Request

```http
POST /api/admin/v1/posts/{id}/schedule
Authorization: Bearer EXAMPLE_API_KEY
Content-Type: application/json

{
  "scheduled_for": "2026-12-18T05:36:26Z"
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
    "id": "01a2639a-4b96-78ba-96db-dda03deac178",
    "title": "Queued",
    "slug": "queued",
    "status": "scheduled",
    "excerpt": "",
    "featured": false,
    "author": {
      "id": "01a2639a-4b95-7a7b-9204-60433d7c76d3",
      "name": "Owner",
      "slug": "owner"
    },
    "categories": [],
    "tags": [],
    "cover_image": null,
    "og_image": null,
    "scheduled_for": "2026-12-18T05:36:26Z",
    "published_at": null,
    "created_at": "2026-12-11T05:36:26Z",
    "updated_at": "2026-12-11T05:36:26Z",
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
