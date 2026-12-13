# POST /api/admin/v1/posts/{id}/review/submit

POST /api/admin/v1/posts/{id}/review/submit

Access: Admin session or API key with draft:write

## Request

```http
POST /api/admin/v1/posts/{id}/review/submit
Authorization: Bearer EXAMPLE_API_KEY
```

## Response · 200 application/json

```json
{
  "review": {
    "id": "01a2639a-6390-702a-9eb1-d3cfd48e3646",
    "content_id": "01a2639a-638b-7add-9f1e-5c4f54d81493",
    "kind": "post",
    "working_copy": false,
    "title": "post under review",
    "status": "pending",
    "note": "",
    "submitted_by": "Owner",
    "submitted_by_agent": false,
    "submitted_at": "2026-12-11T05:36:32.144011Z"
  }
}
```

## Parameters

- `id` (path, required).

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
