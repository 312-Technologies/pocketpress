# GET /api/admin/v1/authors

GET /api/admin/v1/authors

Access: Admin session or API key with draft:read

## Request

```http
GET /api/admin/v1/authors
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 200 application/json

```json
{
  "authors": [
    {
      "id": "01a2639a-4ea4-70af-a390-8b393cffc838",
      "name": "Owner",
      "slug": "owner"
    },
    {
      "id": "01a2639a-4ebe-7dd6-9917-e792718b0850",
      "name": "Ed Writer",
      "slug": "ed-writer"
    }
  ]
}
```

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
