# PATCH /api/admin/v1/media/{id}

PATCH /api/admin/v1/media/{id}

Access: Admin session or API key with media:write

## Request

```http
PATCH /api/admin/v1/media/{id}
Cookie: pp_session=EXAMPLE_SESSION
Content-Type: application/json

{
  "alt": "A scenic photo"
}
```

## Response · 200 application/json

```json
{
  "media": {
    "id": "01a2639a-537c-7e11-bd73-ace6c7ec24a5",
    "url": "/api/files/01a2639a-537c-7e11-bd73-ace6c7ec24a5/photo.png",
    "filename": "photo.png",
    "mime": "image/png",
    "size": 84,
    "width": 4,
    "height": 3,
    "alt": "A scenic photo",
    "created_at": "2026-12-11T05:36:28Z"
  }
}
```

## Parameters

- `id` (path, required).

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
