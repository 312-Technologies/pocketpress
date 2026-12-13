# POST /api/admin/v1/posts/{id}/request-changes

POST /api/admin/v1/posts/{id}/request-changes

Access: Admin session or API key with content:review

## Request

```http
POST /api/admin/v1/posts/{id}/request-changes
Authorization: Bearer EXAMPLE_API_KEY
Content-Type: application/json

{
  "note": "Tighten the intro."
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
    "review_status": "changes_requested",
    "review_note": "Tighten the intro.",
    "reviewed_by": "01a2639a-58b6-72a7-a762-e802b0cbf90b",
    "reviewed_at": "2026-12-11T05:36:29Z",
    "submitted_for_review_at": "2026-12-11T05:36:29Z",
    "id": "01a2639a-58b7-7177-9696-1ff49c303ce8",
    "title": "Needs work",
    "slug": "needs-work",
    "status": "draft",
    "excerpt": "",
    "featured": false,
    "author": {
      "id": "01a2639a-58b6-72a7-a762-e802b0cbf90b",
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
