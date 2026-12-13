# PATCH /api/admin/v1/posts/{id}/working-draft

Save changes without changing the published entry. Use If-None-Match: * for the first copy or If-Match for an existing copy.

Access: Admin session or API key with draft:write

## Request

```http
PATCH /api/admin/v1/posts/{id}/working-draft
Authorization: Bearer EXAMPLE_API_KEY
Content-Type: application/json
If-Match: "<current-draft-etag>"

{
  "seo_noindex": true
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
    "id": "01a2639a-6323-7042-b7da-1fda51dde4d3",
    "title": "Campaign announcement",
    "slug": "campaign",
    "status": "draft",
    "excerpt": "",
    "featured": false,
    "author": {
      "id": "01a2639a-6321-7bf2-9ffe-6134faa2cce2",
      "name": "Owner",
      "slug": "owner"
    },
    "categories": [],
    "tags": [],
    "cover_image": null,
    "og_image": null,
    "scheduled_for": null,
    "published_at": "2026-12-11T05:35:32Z",
    "created_at": "2026-12-11T05:36:32Z",
    "updated_at": "2026-12-11T05:36:32.037499Z",
    "custom_fields": {},
    "content_json": "{}",
    "content_html": "",
    "seo_title": "",
    "seo_description": "",
    "seo_noindex": true,
    "canonical_url": ""
  },
  "working_draft": {
    "id": "01a2639a-6325-7753-bcb9-b1dab60873a4",
    "scheduled_for": null,
    "updated_at": "2026-12-11T05:36:32.037499Z"
  }
}
```

## Parameters

- `id` (path, required).
- `If-Match` (header, optional). Current working draft ETag for optimistic concurrency.

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
