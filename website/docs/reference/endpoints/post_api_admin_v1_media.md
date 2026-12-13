# POST /api/admin/v1/media

Upload an image to the root or a specified folder

Access: Admin session or API key with media:write

## Request

```http
POST /api/admin/v1/media
Cookie: pp_session=EXAMPLE_SESSION
Content-Type: multipart/form-data

file = @cover.png
```

## Response · 201 application/json

```json
{
  "media": {
    "id": "01a2639a-4b5c-7052-b6f5-162fe9ba1b77",
    "url": "/api/files/01a2639a-4b5c-7052-b6f5-162fe9ba1b77/studio-logo.png",
    "filename": "studio-logo.png",
    "mime": "image/png",
    "size": 84,
    "width": 4,
    "height": 3,
    "alt": "",
    "created_at": "2026-12-11T05:36:25.948257Z"
  }
}
```

Documented response codes: 201, 400, 401, 404, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
