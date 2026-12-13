# PATCH /api/admin/v1/webhooks/{id}

PATCH /api/admin/v1/webhooks/{id}

Access: Owner session or API key with webhooks:write

## Request

```http
PATCH /api/admin/v1/webhooks/{id}
Cookie: pp_session=EXAMPLE_SESSION
Content-Type: application/json

{
  "active": false,
  "events": [
    "post.deleted"
  ],
  "name": "Rebuild (staging)"
}
```

## Response · 200 application/json

```json
{
  "webhook": {
    "filters": {
      "category_ids": [],
      "tag_ids": []
    },
    "id": "01a2639a-6055-7cc9-9ecf-4cf4e845049d",
    "name": "Rebuild (staging)",
    "url": "https://example.com/api/pocketpress-webhook",
    "events": [
      "post.deleted"
    ],
    "category_ids": [],
    "tag_ids": [],
    "active": false,
    "created_at": "2026-12-11T05:36:31Z"
  }
}
```

## Parameters

- `id` (path, required).

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
