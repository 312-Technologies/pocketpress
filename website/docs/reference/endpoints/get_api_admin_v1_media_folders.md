# GET /api/admin/v1/media-folders

List all media folders and their parent IDs

Access: Admin session or API key with media:read

## Request

```http
GET /api/admin/v1/media-folders
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 200 application/json

```json
{
  "folders": [
    {
      "id": "01a2639a-6a5e-70a0-9068-5b301dcd7f4a",
      "name": "Archive",
      "parent_id": ""
    },
    {
      "id": "01a2639a-6a5d-78ae-acea-73eacc04cbaa",
      "name": "Campaigns",
      "parent_id": ""
    },
    {
      "id": "01a2639a-6a5e-7e6b-a92c-f74e4efda06a",
      "name": "Hero",
      "parent_id": "01a2639a-6a5e-75b8-976d-d5bcef7803da"
    },
    {
      "id": "01a2639a-6a5e-75b8-976d-d5bcef7803da",
      "name": "Visuals",
      "parent_id": ""
    }
  ]
}
```

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
