# POST /api/admin/v1/posts/import/export

POST /api/admin/v1/posts/import/export

Access: Admin session or API key with draft:write + content:import + taxonomy:write

## Request

```http
POST /api/admin/v1/posts/import/export
Authorization: Bearer EXAMPLE_API_KEY
Content-Type: application/json

{
  "posts": [
    {
      "title": "First import",
      "slug": "first-import",
      "excerpt": "",
      "categories": [
        "News"
      ],
      "tags": [
        "Release"
      ],
      "content_html": "<p>Ready to edit</p>",
      "content_json": "{\"root\":{\"type\":\"root\",\"children\":[{\"type\":\"paragraph\",\"children\":[]}]}}"
    },
    {
      "title": "Second import",
      "slug": "second-import",
      "excerpt": "",
      "categories": [
        "News"
      ],
      "tags": [
        "Release"
      ],
      "content_html": "<p>Ready to edit</p>",
      "content_json": "{\"root\":{\"type\":\"root\",\"children\":[{\"type\":\"paragraph\",\"children\":[]}]}}"
    }
  ]
}
```

## Response · 201 application/json

```json
{
  "posts": [
    {
      "id": "01a2639a-4fa5-714c-a810-bea2b473d89b",
      "title": "First import",
      "slug": "first-import"
    },
    {
      "id": "01a2639a-4fa5-7451-9c1b-a95ad5180187",
      "title": "Second import",
      "slug": "second-import"
    }
  ]
}
```

Documented response codes: 201, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
