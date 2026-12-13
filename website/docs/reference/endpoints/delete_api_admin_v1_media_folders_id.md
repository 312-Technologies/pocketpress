# DELETE /api/admin/v1/media-folders/{id}

Delete an empty media folder

Access: Admin session or API key with media:delete

## Request

```http
DELETE /api/admin/v1/media-folders/{id}
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 204

```text
No response body.
```

## Parameters

- `id` (path, required).

Documented response codes: 204, 401, 404, 409, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
