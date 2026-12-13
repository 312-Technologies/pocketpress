# POST /api/admin/v1/posts/{id}/withdraw-review

POST /api/admin/v1/posts/{id}/withdraw-review

Access: Admin session or API key with draft:write

## Request

```http
POST /api/admin/v1/posts/{id}/withdraw-review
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
    "id": "01a2639a-58eb-71d4-a23b-a64acb8dce46",
    "title": "Withdraw me",
    "slug": "withdraw-me",
    "status": "draft",
    "excerpt": "",
    "featured": false,
    "author": {
      "id": "01a2639a-58ea-748c-9b57-92ee2bef4925",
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
