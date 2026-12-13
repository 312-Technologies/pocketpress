# POST /api/admin/v1/webhooks

POST /api/admin/v1/webhooks

Access: Owner session or API key with webhooks:write

## Request

```http
POST /api/admin/v1/webhooks
Cookie: pp_session=EXAMPLE_SESSION
Content-Type: application/json

{
  "events": [
    "post.published",
    "post.updated"
  ],
  "name": "Rebuild site",
  "url": "https://example.com/api/pocketpress-webhook"
}
```

## Response · 201 application/json

```json
{
  "secret": "EXAMPLE_SECRET",
  "webhook": {
    "filters": {
      "category_ids": [],
      "tag_ids": []
    },
    "id": "01a2639a-6055-7cc9-9ecf-4cf4e845049d",
    "name": "Rebuild site",
    "url": "https://example.com/api/pocketpress-webhook",
    "events": [
      "post.published",
      "post.updated"
    ],
    "category_ids": [],
    "tag_ids": [],
    "active": true,
    "created_at": "2026-12-11T05:36:31.31784Z"
  }
}
```

Documented response codes: 201, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
