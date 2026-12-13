# GET /api/admin/v1/webhooks/{id}/deliveries

GET /api/admin/v1/webhooks/{id}/deliveries

Access: Owner session or API key with webhooks:read

## Request

```http
GET /api/admin/v1/webhooks/{id}/deliveries
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 200 application/json

```json
{
  "deliveries": [
    {
      "id": "01a2639a-61f3-78f1-8785-3d7395c755e5",
      "event": "webhook.test",
      "event_id": "evt_01a2639a-61f3-78ae-84ce-83f5b2e41d7b",
      "status": "pending",
      "attempt": 0,
      "response_code": null,
      "response_body": null,
      "next_attempt_at": "2026-12-11T05:36:31Z",
      "delivered_at": null,
      "created_at": "2026-12-11T05:36:31Z"
    }
  ],
  "meta": {
    "page": 1,
    "per_page": 20,
    "total_items": 1,
    "total_pages": 1
  }
}
```

## Parameters

- `id` (path, required).

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
