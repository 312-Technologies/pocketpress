# PATCH /api/admin/v1/categories/{id}

PATCH /api/admin/v1/categories/{id}

Access: Admin session or API key with taxonomy:write

## Request

```http
PATCH /api/admin/v1/categories/{id}
Cookie: pp_session=EXAMPLE_SESSION
Content-Type: application/json

{
  "name": "Technology"
}
```

## Response · 200 application/json

```json
{
  "category": {
    "id": "01a2639a-4bda-75f7-821b-6ce210c1b30a",
    "name": "Technology",
    "slug": "tech",
    "description": "",
    "created_at": "2026-12-11T05:36:26Z",
    "updated_at": "2026-12-11T05:36:26Z"
  }
}
```

## Parameters

- `id` (path, required).

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
