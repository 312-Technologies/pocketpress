# POST /api/admin/v1/posts/import/ghost

POST /api/admin/v1/posts/import/ghost

Access: Admin session or API key with draft:write + content:publish + content:import + taxonomy:write

## Request

```http
POST /api/admin/v1/posts/import/ghost
Authorization: Bearer EXAMPLE_API_KEY
Content-Type: application/json

{
  "posts": [
    {
      "id": "1",
      "title": "Ghost Import",
      "slug": "ghost-import",
      "html": "<p>Hello <strong>Ghost</strong>.</p>",
      "type": "post",
      "status": "draft"
    }
  ],
  "tags": [],
  "posts_tags": []
}
```

## Response · 200 application/json

```json
{
  "failed": [],
  "imported": [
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
        "id": "01a2639a-4fe5-7700-b5f1-b115bb26453a",
        "title": "Ghost Import",
        "slug": "ghost-import",
        "status": "draft",
        "excerpt": "",
        "featured": false,
        "author": {
          "id": "01a2639a-4fe3-75bc-9bc2-e41977c69138",
          "name": "Owner",
          "slug": "owner"
        },
        "categories": [],
        "tags": [],
        "cover_image": null,
        "og_image": null,
        "scheduled_for": null,
        "published_at": null,
        "created_at": "2026-12-11T05:36:27Z",
        "updated_at": "2026-12-11T05:36:27Z",
        "custom_fields": {},
        "content_json": "{\"root\":{\"children\":[{\"children\":[{\"detail\":0,\"format\":0,\"mode\":\"normal\",\"style\":\"\",\"text\":\"Hello\",\"type\":\"text\",\"version\":1},{\"detail\":0,\"format\":1,\"mode\":\"normal\",\"style\":\"\",\"text\":\"Ghost\",\"type\":\"text\",\"version\":1},{\"detail\":0,\"format\":0,\"mode\":\"normal\",\"style\":\"\",\"text\":\".\",\"type\":\"text\",\"version\":1}],\"direction\":\"ltr\",\"format\":\"\",\"indent\":0,\"type\":\"paragraph\",\"version\":1}],\"direction\":\"ltr\",\"format\":\"\",\"indent\":0,\"type\":\"root\",\"version\":1}}",
        "content_html": "<p>Hello <strong>Ghost</strong>.</p>",
        "seo_title": "",
        "seo_description": "",
        "seo_noindex": false,
        "canonical_url": ""
      },
      "source_key": "ghost-import"
    }
  ]
}
```

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
