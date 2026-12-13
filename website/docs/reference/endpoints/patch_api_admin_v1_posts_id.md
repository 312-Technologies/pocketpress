# PATCH /api/admin/v1/posts/{id}

PATCH /api/admin/v1/posts/{id}

Access: Admin session or API key with draft:write (also content:publish outside drafts)

## Request

```http
PATCH /api/admin/v1/posts/{id}
Authorization: Bearer EXAMPLE_API_KEY
Content-Type: application/json

{
  "title": "Second Renamed"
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
    "id": "01a2639a-4c98-73a1-a6b1-5aa386e8ab1d",
    "title": "Second Renamed",
    "slug": "custom-slug",
    "status": "draft",
    "excerpt": "",
    "featured": false,
    "author": {
      "id": "01a2639a-4c96-75a9-a5ad-d28df84b81d2",
      "name": "Owner",
      "slug": "owner"
    },
    "categories": [],
    "tags": [],
    "cover_image": null,
    "og_image": null,
    "scheduled_for": null,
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
