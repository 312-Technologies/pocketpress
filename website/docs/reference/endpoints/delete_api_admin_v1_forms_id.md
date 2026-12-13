# DELETE /api/admin/v1/forms/{id}

Delete a form that has no submissions

Access: Admin session or API key with forms:write + submissions:delete

## Request

```http
DELETE /api/admin/v1/forms/{id}
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 204

```text
No response body.
```

## Parameters

- `id` (path, required).

Documented response codes: 204, 401, 403, 404, 409

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
