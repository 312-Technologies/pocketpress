# POST /api/admin/v1/posts/import/wordpress

POST /api/admin/v1/posts/import/wordpress

Access: Admin session or API key with draft:write + content:publish + content:import + taxonomy:write

## Request

```http
POST /api/admin/v1/posts/import/wordpress
Authorization: Bearer EXAMPLE_API_KEY
Content-Type: multipart/form-data

file = @export.xml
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
        "id": "01a2639a-5066-7cb5-a829-b550b34dc284",
        "title": "WP Import",
        "slug": "wp-import",
        "status": "published",
        "excerpt": "",
        "featured": false,
        "author": {
          "id": "01a2639a-5065-7dda-9bbd-4e2cc42464d1",
          "name": "Owner",
          "slug": "owner"
        },
        "categories": [],
        "tags": [],
        "cover_image": null,
        "og_image": null,
        "scheduled_for": null,
        "published_at": "2024-01-01T00:00:00Z",
        "created_at": "2026-12-11T05:36:27Z",
        "updated_at": "2026-12-11T05:36:27Z",
        "custom_fields": {},
        "content_json": "{\"root\":{\"children\":[{\"children\":[{\"detail\":0,\"format\":0,\"mode\":\"normal\",\"style\":\"\",\"text\":\"Hello\",\"type\":\"text\",\"version\":1},{\"detail\":0,\"format\":2,\"mode\":\"normal\",\"style\":\"\",\"text\":\"WP\",\"type\":\"text\",\"version\":1},{\"detail\":0,\"format\":0,\"mode\":\"normal\",\"style\":\"\",\"text\":\".\",\"type\":\"text\",\"version\":1}],\"direction\":\"ltr\",\"format\":\"\",\"indent\":0,\"type\":\"paragraph\",\"version\":1}],\"direction\":\"ltr\",\"format\":\"\",\"indent\":0,\"type\":\"root\",\"version\":1}}",
        "content_html": "<p>Hello <em>WP</em>.</p>",
        "seo_title": "",
        "seo_description": "",
        "seo_noindex": false,
        "canonical_url": ""
      },
      "source_key": "wp-import"
    }
  ]
}
```

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
