# POST /api/admin/v1/integrations/pexels/import

Import a Pexels photo into the media library

Access: Admin session or API key with media:write

## Request

```http
POST /api/admin/v1/integrations/pexels/import
Cookie: pp_session=EXAMPLE_SESSION
Content-Type: application/json

{
  "id": 42,
  "folder_id": ""
}
```

## Response · 201 application/json

```json
{
  "media": {
    "id": "01a2639a-4b5c-7052-b6f5-162fe9ba1b77",
    "url": "/api/files/01a2639a-4b5c-7052-b6f5-162fe9ba1b77/pexels-42.png",
    "filename": "pexels-42.png",
    "mime": "image/png",
    "size": 84,
    "width": 4,
    "height": 3,
    "alt": "Lake",
    "created_at": "2026-12-11T05:36:25.948257Z"
  }
}
```

Documented response codes: 201, 400, 401, 403, 409, 502

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
