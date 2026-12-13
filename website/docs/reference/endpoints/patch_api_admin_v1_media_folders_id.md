# PATCH /api/admin/v1/media-folders/{id}

Rename a folder or move its subtree to a new parent

Access: Admin session or API key with media:write

## Request

```http
PATCH /api/admin/v1/media-folders/{id}
Cookie: pp_session=EXAMPLE_SESSION
Content-Type: application/json

{
  "name": "Visuals",
  "parent_id": "01a2639a-6a5e-70a0-9068-5b301dcd7f4a"
}
```

## Response · 200 application/json

```json
{
  "folder": {
    "id": "01a2639a-6a5e-75b8-976d-d5bcef7803da",
    "name": "Visuals",
    "parent_id": "01a2639a-6a5e-70a0-9068-5b301dcd7f4a"
  }
}
```

## Parameters

- `id` (path, required).

Documented response codes: 200, 400, 401, 404, 409, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
