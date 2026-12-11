# PATCH /api/agent/v1/content/{id}/working-draft

PATCH /api/agent/v1/content/{id}/working-draft

Access: Agent key · draft:write

## Request

```http
PATCH /api/agent/v1/content/{id}/working-draft
Authorization: Bearer EXAMPLE_AGENT_KEY
Content-Type: application/json
If-Match: "<current-draft-etag>"

{
  "title": "Suggested title"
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
    "id": "01a2639a-74a0-762a-9f71-c382141fde2b",
    "title": "Suggested title",
    "slug": "public-title",
    "status": "draft",
    "excerpt": "",
    "featured": false,
    "author": {
      "id": "01a2639a-749f-7956-84b6-1c10c231cf10",
      "name": "Owner",
      "slug": "owner"
    },
    "categories": [],
    "tags": [],
    "cover_image": null,
    "og_image": null,
    "scheduled_for": null,
    "published_at": "2026-12-11T05:36:36Z",
    "created_at": "2026-12-11T05:36:36Z",
    "updated_at": "2026-12-11T05:36:36.515012Z",
    "custom_fields": {},
    "content_json": "{}",
    "content_html": "",
    "seo_title": "",
    "seo_description": "",
    "seo_noindex": false,
    "canonical_url": ""
  },
  "working_draft": {
    "id": "01a2639a-74a2-7f0b-9fbc-f7f16fb24ab9",
    "scheduled_for": null,
    "updated_at": "2026-12-11T05:36:36.515012Z"
  }
}
```

## Parameters

- `id` (path, required).
- `If-Match` (header, optional). Current working draft ETag for optimistic concurrency.

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
