# POST /api/admin/v1/posts/{id}/working-draft/schedule

POST /api/admin/v1/posts/{id}/working-draft/schedule

Access: Admin session or API key with content:publish

## Request

```http
POST /api/admin/v1/posts/{id}/working-draft/schedule
Authorization: Bearer EXAMPLE_API_KEY
Content-Type: application/json
If-Match: "<current-draft-etag>"

{
  "scheduled_for": "2026-12-11T06:36:36.437462Z"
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
    "kind": "page",
    "id": "01a2639a-744f-77bc-9676-ee00587812b1",
    "title": "Redesigned landing",
    "slug": "new-home",
    "status": "scheduled",
    "excerpt": "",
    "featured": false,
    "author": {
      "id": "01a2639a-744e-7493-9848-0fbb8d22079c",
      "name": "Owner",
      "slug": "owner"
    },
    "categories": [],
    "tags": [],
    "cover_image": null,
    "og_image": null,
    "scheduled_for": "2026-12-11T06:36:36.437462Z",
    "published_at": "2026-12-11T05:36:36Z",
    "created_at": "2026-12-11T05:36:36Z",
    "updated_at": "2026-12-11T05:36:36.437754Z",
    "custom_fields": {},
    "content_json": "{}",
    "content_html": "",
    "seo_title": "",
    "seo_description": "",
    "seo_noindex": false,
    "canonical_url": ""
  },
  "working_draft": {
    "id": "01a2639a-7453-78f1-9a4f-9dcec081e2d4",
    "scheduled_for": "2026-12-11T06:36:36.437462Z",
    "updated_at": "2026-12-11T05:36:36.437754Z"
  }
}
```

## Parameters

- `id` (path, required).
- `If-Match` (header, optional). Current working draft ETag for optimistic concurrency.

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
