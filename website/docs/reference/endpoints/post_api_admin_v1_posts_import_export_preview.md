# POST /api/admin/v1/posts/import/export/preview

POST /api/admin/v1/posts/import/export/preview

Access: Admin session or API key with content:import

## Request

```http
POST /api/admin/v1/posts/import/export/preview?format=ghost
Authorization: Bearer EXAMPLE_API_KEY
Content-Type: application/json

{
  "data": {
    "posts": [
      {
        "title": "Existing post",
        "html": "<h2>Body</h2>",
        "custom_excerpt": "<p>Summary</p>"
      },
      {
        "title": "Second post",
        "html": "<p>Hello</p>",
        "status": "published"
      },
      {
        "title": "Page item",
        "type": "page"
      }
    ]
  }
}
```

## Response · 200 application/json

```json
{
  "posts": [
    {
      "title": "Existing post",
      "slug": "existing-post",
      "excerpt": "Summary",
      "categories": [],
      "tags": [],
      "content_html": "<h2>Body</h2>",
      "slug_taken": true,
      "warnings": []
    },
    {
      "title": "Second post",
      "slug": "second-post",
      "excerpt": "",
      "categories": [],
      "tags": [],
      "content_html": "<p>Hello</p>",
      "slug_taken": false,
      "warnings": []
    }
  ],
  "skipped": 1
}
```

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
