# GET /api/admin/v1/media

List media across the library or in a single folder

Access: Admin session or API key with media:read

## Request

```http
GET /api/admin/v1/media
Cookie: pp_session=EXAMPLE_SESSION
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

## Parameters

- `folder_id` (query, optional). Omit to search the whole library. An empty value selects root files. A folder ID selects its immediate files.
- `search` (query, optional).
- `sort` (query, optional). Sort all matching files by original filename, MIME type, byte size, or upload date before pagination.
- `order` (query, optional). Defaults to descending for date and ascending for the other columns. Ties use the file ID in the same direction.
- `page` (query, optional). 1-based page number. Defaults to 1; invalid/non-positive values fall back to 1.
- `per_page` (query, optional).

Documented response codes: 200, 400, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
