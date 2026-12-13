# GET /api/admin/v1/posts/{id}/agent-activity

GET /api/admin/v1/posts/{id}/agent-activity

Access: Admin session or API key with draft:read

## Request

```http
GET /api/admin/v1/posts/{id}/agent-activity
Authorization: Bearer EXAMPLE_API_KEY
```

## Response · 200 application/json

```json
{
  "activity": [
    {
      "id": "01a2639a-7354-706d-9cae-a442c2eda961",
      "agent_id": "01a2639a-7353-791f-af55-66e9daea3026",
      "agent_name": "Publisher",
      "action": "published",
      "created_at": "2026-12-11T05:36:36Z"
    },
    {
      "id": "01a2639a-7352-73a1-8e56-c751c5355725",
      "agent_id": "01a2639a-734c-7d52-8d2c-96e5259b3a9b",
      "agent_name": "Editorial agent",
      "action": "updated",
      "created_at": "2026-12-11T05:36:36Z"
    },
    {
      "id": "01a2639a-7350-7da4-b671-b522683a9d4a",
      "agent_id": "01a2639a-734c-7d52-8d2c-96e5259b3a9b",
      "agent_name": "Editorial agent",
      "action": "created",
      "created_at": "2026-12-11T05:36:36Z"
    }
  ]
}
```

## Parameters

- `id` (path, required).

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
