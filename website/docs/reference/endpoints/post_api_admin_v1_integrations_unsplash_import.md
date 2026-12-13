# POST /api/admin/v1/integrations/unsplash/import

Link an Unsplash photo into the media library

Access: Admin session or API key with media:write

## Request

```http
POST /api/admin/v1/integrations/unsplash/import
Cookie: pp_session=EXAMPLE_SESSION
Content-Type: application/json

{
  "id": "aX-24",
  "folder_id": ""
}
```

## Response · 201 application/json

```json
{
  "media": {
    "id": "01a2639a-4b5c-7052-b6f5-162fe9ba1b77",
    "url": "https://images.unsplash.com/photo-example?ixid=sample&w=1080",
    "filename": "unsplash-aX-24.jpg",
    "mime": "image/jpeg",
    "size": 0,
    "width": 4,
    "height": 3,
    "alt": "Lake",
    "created_at": "2026-12-11T05:36:25.948257Z",
    "unsplash": {
      "profile": "https://unsplash.com/@ada?utm_source=pocketpress&utm_medium=referral",
      "photographer": "Ada",
      "url": "https://images.unsplash.com/photo-example?ixid=sample&w=1080"
    }
  }
}
```

Documented response codes: 201, 400, 401, 403, 409, 502

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
