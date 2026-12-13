# POST /api/admin/v1/posts/{id}/review/changes

POST /api/admin/v1/posts/{id}/review/changes

Access: Admin session or API key with content:review

## Request

```http
POST /api/admin/v1/posts/{id}/review/changes
Authorization: Bearer EXAMPLE_API_KEY
Content-Type: application/json

{
  "note": "Add the source.",
  "review_id": "01a2639a-638c-781a-b451-5c2f7ea64161"
}
```

## Response · 200 application/json

```json
{
  "review": {
    "id": "01a2639a-638c-781a-b451-5c2f7ea64161",
    "content_id": "01a2639a-638b-7add-9f1e-5c4f54d81493",
    "kind": "post",
    "working_copy": false,
    "title": "post under review",
    "status": "changes_requested",
    "note": "Add the source.",
    "submitted_by": "Copywriter",
    "submitted_by_agent": true,
    "submitted_at": "2026-12-11T05:36:32.140531Z"
  }
}
```

## Parameters

- `id` (path, required).

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
