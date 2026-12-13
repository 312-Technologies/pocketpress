# PUT /api/admin/v1/categories/{id}/template

Set the default post template for a category. Send an empty template_id to clear it.

Access: Owner session or API key with taxonomy:write

## Request

```http
PUT /api/admin/v1/categories/{id}/template
Cookie: pp_session=EXAMPLE_SESSION
Content-Type: application/json

{
  "template_id": "01a2639a-5a37-755b-a03f-e90ea3d4367c"
}
```

## Response · 204

```text
No response body.
```

## Parameters

- `id` (path, required).

Documented response codes: 204, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
