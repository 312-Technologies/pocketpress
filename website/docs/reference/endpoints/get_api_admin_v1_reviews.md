# GET /api/admin/v1/reviews

GET /api/admin/v1/reviews

Access: Admin session or API key with draft:read

## Request

```http
GET /api/admin/v1/reviews
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 200 application/json

```json
{
  "reviews": [
    {
      "id": "01a2639a-638c-781a-b451-5c2f7ea64161",
      "content_id": "01a2639a-638b-7add-9f1e-5c4f54d81493",
      "kind": "post",
      "working_copy": false,
      "title": "post under review",
      "status": "pending",
      "note": "",
      "submitted_by": "Copywriter",
      "submitted_by_agent": true,
      "submitted_at": "2026-12-11T05:36:32.140531Z"
    }
  ]
}
```

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
