# PUT /api/admin/v1/media/{id}/folder

Move a file into a folder or back to the root

Access: Admin session or API key with media:write

## Request

```http
PUT /api/admin/v1/media/{id}/folder
Cookie: pp_session=EXAMPLE_SESSION
Content-Type: application/json

{
  "folder_id": "01a2639a-6ad4-77a8-b7c3-18c453604002"
}
```

## Response · 200 application/json

```json
{
  "media": {
    "folder_id": "01a2639a-6ad4-77a8-b7c3-18c453604002",
    "id": "01a2639a-6ad5-7b3b-a62c-bab6b259971a",
    "url": "/api/files/01a2639a-6ad5-7b3b-a62c-bab6b259971a/portrait.png",
    "filename": "portrait.png",
    "mime": "image/png",
    "size": 84,
    "width": 4,
    "height": 3,
    "alt": "Portrait in profile",
    "created_at": "2026-12-11T05:36:34Z"
  }
}
```

## Parameters

- `id` (path, required).

Documented response codes: 200, 400, 401, 404, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
