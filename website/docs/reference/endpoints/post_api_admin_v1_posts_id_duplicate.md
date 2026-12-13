# POST /api/admin/v1/posts/{id}/duplicate

POST /api/admin/v1/posts/{id}/duplicate

Access: Admin session or API key with draft:read + draft:write

## Request

```http
POST /api/admin/v1/posts/{id}/duplicate
Authorization: Bearer EXAMPLE_API_KEY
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
    "id": "01a2639a-4da1-78fc-9081-657ab064532c",
    "title": "Copy of Original",
    "slug": "original-copy",
    "status": "draft",
    "excerpt": "",
    "featured": true,
    "author": {
      "id": "01a2639a-4d9e-7f1f-98eb-3615523e3d91",
      "name": "Owner",
      "slug": "owner"
    },
    "categories": [
      {
        "id": "01a2639a-4d9f-7ac1-9ace-a6ac8774d4c5",
        "name": "News",
        "slug": "news"
      }
    ],
    "tags": [
      {
        "id": "01a2639a-4da0-7242-af69-2f9bcf5d3f90",
        "name": "Go",
        "slug": "go"
      }
    ],
    "cover_image": null,
    "og_image": null,
    "scheduled_for": null,
    "published_at": null,
    "created_at": "2026-12-11T05:36:26Z",
    "updated_at": "2026-12-11T05:36:26Z",
    "custom_fields": {},
    "content_json": "{\"k\":\"v\"}",
    "content_html": "<p>body</p>",
    "seo_title": "",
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
