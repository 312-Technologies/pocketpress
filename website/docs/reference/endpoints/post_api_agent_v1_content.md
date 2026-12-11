# POST /api/agent/v1/content

POST /api/agent/v1/content

Access: Agent key · draft:write

## Request

```http
POST /api/agent/v1/content
Authorization: Bearer EXAMPLE_AGENT_KEY
Content-Type: application/json

{
  "content_html": "<p>Draft copy</p>",
  "cover_image": "01a2639a-734e-74c2-8ca5-8e6a8b8bda76",
  "kind": "page",
  "title": "Agent draft"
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
    "kind": "page",
    "id": "01a2639a-7350-79df-94cd-7b689bf55a6e",
    "title": "Agent draft",
    "slug": "agent-draft",
    "status": "draft",
    "excerpt": "",
    "featured": false,
    "author": {
      "id": "01a2639a-730f-7710-8093-c05092f568e0",
      "name": "Owner",
      "slug": "owner"
    },
    "categories": [],
    "tags": [],
    "cover_image": {
      "id": "01a2639a-734e-74c2-8ca5-8e6a8b8bda76",
      "url": "/api/files/01a2639a-734e-74c2-8ca5-8e6a8b8bda76/agent.png",
      "alt": "",
      "width": 4,
      "height": 3
    },
    "og_image": null,
    "scheduled_for": null,
    "published_at": null,
    "created_at": "2026-12-11T05:36:36Z",
    "updated_at": "2026-12-11T05:36:36Z",
    "custom_fields": {},
    "content_json": "{}",
    "content_html": "<p>Draft copy</p>",
    "seo_title": "",
    "seo_description": "",
    "seo_noindex": false,
    "canonical_url": ""
  }
}
```

Documented response codes: 201, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
