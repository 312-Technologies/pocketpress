# POST /api/admin/v1/media-folders

Create a folder in the root or an existing folder

Access: Admin session or API key with media:write

## Request

```http
POST /api/admin/v1/media-folders
Cookie: pp_session=EXAMPLE_SESSION
Content-Type: application/json

{
  "name": "Press",
  "parent_id": ""
}
```

## Response · 201 application/json

```json
{
  "folder": {
    "id": "01a2639a-5345-7e8a-96ac-251a0e44ca58",
    "name": "Press",
    "parent_id": ""
  }
}
```

Documented response codes: 201, 400, 401, 404, 409, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
