# GET /api/admin/v1/calendar

GET /api/admin/v1/calendar

Access: Admin session or API key with draft:read

## Request

```http
GET /api/admin/v1/calendar?from=2026-12-09&to=2026-12-25
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 200 application/json

```json
{
  "entries": [
    {
      "id": "01a2639a-4b99-7109-b983-9ae0198d1624",
      "title": "Shipped",
      "slug": "shipped",
      "status": "published",
      "locale": "en",
      "author": {
        "id": "01a2639a-4b95-7a7b-9204-60433d7c76d3",
        "name": "Owner",
        "slug": "owner"
      },
      "at": "2026-12-10T05:36:26Z",
      "scheduled_for": null,
      "published_at": "2026-12-10T05:36:26Z"
    },
    {
      "id": "01a2639a-4b96-78ba-96db-dda03deac178",
      "title": "Queued",
      "slug": "queued",
      "status": "scheduled",
      "locale": "en",
      "author": {
        "id": "01a2639a-4b95-7a7b-9204-60433d7c76d3",
        "name": "Owner",
        "slug": "owner"
      },
      "at": "2026-12-18T05:36:26Z",
      "scheduled_for": "2026-12-18T05:36:26Z",
      "published_at": null
    }
  ]
}
```

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
