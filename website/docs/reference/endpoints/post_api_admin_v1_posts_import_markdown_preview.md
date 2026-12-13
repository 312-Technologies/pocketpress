# POST /api/admin/v1/posts/import/markdown/preview

POST /api/admin/v1/posts/import/markdown/preview

Access: Admin session or API key with content:import

## Request

```http
POST /api/admin/v1/posts/import/markdown/preview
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

## Response · 200 application/json

```json
{
  "preview": {
    "title": "Imported article",
    "slug": "imported-article",
    "excerpt": "",
    "featured": true,
    "content_json": "{\"root\":{\"type\":\"root\",\"children\":[]}}",
    "content_html": "<h1>Hello</h1><p>Body</p>",
    "categories": [
      {
        "name": "News",
        "slug": "news",
        "existing_id": ""
      }
    ],
    "tags": [
      {
        "name": "Release",
        "slug": "release",
        "existing_id": ""
      }
    ],
    "warnings": [],
    "errors": {}
  }
}
```

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
