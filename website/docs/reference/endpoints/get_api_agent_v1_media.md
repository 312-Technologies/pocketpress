# GET /api/agent/v1/media

GET /api/agent/v1/media

Access: Agent key · media:read

## Request

```http
GET /api/agent/v1/media
Authorization: Bearer EXAMPLE_AGENT_KEY
```

## Response · 200 application/json

```json
{
  "media": [
    {
      "id": "01a2639a-530e-7007-9ba6-3aa2670506b5",
      "url": "/api/files/01a2639a-530e-7007-9ba6-3aa2670506b5/gamma-report.png",
      "filename": "gamma-report.png",
      "mime": "image/png",
      "size": 84,
      "width": 4,
      "height": 3,
      "alt": "",
      "created_at": "2026-12-11T05:36:27Z"
    },
    {
      "id": "01a2639a-530d-7392-92e4-c3940789413e",
      "url": "/api/files/01a2639a-530d-7392-92e4-c3940789413e/beta.png",
      "filename": "beta.png",
      "mime": "image/png",
      "size": 84,
      "width": 4,
      "height": 3,
      "alt": "",
      "created_at": "2026-12-11T05:36:27Z"
    },
    {
      "id": "01a2639a-530b-7c15-b401-817888b3c924",
      "url": "/api/files/01a2639a-530b-7c15-b401-817888b3c924/alpha.png",
      "filename": "alpha.png",
      "mime": "image/png",
      "size": 84,
      "width": 4,
      "height": 3,
      "alt": "",
      "created_at": "2026-12-11T05:36:27Z"
    }
  ],
  "meta": {
    "page": 1,
    "per_page": 40,
    "total_items": 3,
    "total_pages": 1
  }
}
```

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
