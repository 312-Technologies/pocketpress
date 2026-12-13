# POST /api/admin/v1/posts/import/markdown

POST /api/admin/v1/posts/import/markdown

Access: Admin session or API key with draft:write + content:publish + content:import + taxonomy:write

## Request

```http
POST /api/admin/v1/posts/import/markdown
Authorization: Bearer EXAMPLE_API_KEY
Content-Type: application/json

{
  "content_html": "<h1>Hello</h1><p>Body</p>",
  "content_json": "{\"root\":{\"type\":\"root\",\"children\":[]}}",
  "featured": true,
  "filename": "release.md",
  "markdown": "---\ntitle: Imported article\ncategories: [News]\ntags: [Release]\n---\n# Hello\n\nBody"
}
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
    "id": "01a2639a-5126-75a9-a48d-06f60c2384dc",
    "title": "Imported article",
    "slug": "imported-article",
    "status": "draft",
    "excerpt": "",
    "featured": true,
    "author": {
      "id": "01a2639a-510c-75e3-89dd-88ddc4a9862f",
      "name": "Editor",
      "slug": "editor"
    },
    "categories": [
      {
        "id": "01a2639a-5126-74b3-9791-5d971656924b",
        "name": "News",
        "slug": "news"
      }
    ],
    "tags": [
      {
        "id": "01a2639a-5126-751c-8d02-d18bbb6d078c",
        "name": "Release",
        "slug": "release"
      }
    ],
    "cover_image": null,
    "og_image": null,
    "scheduled_for": null,
    "published_at": null,
    "created_at": "2026-12-11T05:36:27Z",
    "updated_at": "2026-12-11T05:36:27Z",
    "custom_fields": {},
    "content_json": "{\"root\":{\"type\":\"root\",\"children\":[]}}",
    "content_html": "<h1>Hello</h1><p>Body</p>",
    "seo_title": "",
    "seo_description": "",
    "seo_noindex": false,
    "canonical_url": ""
  }
}
```

Documented response codes: 201, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
