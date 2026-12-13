# DELETE /api/admin/v1/forms/{id}/submissions/{submissionID}

Delete one response belonging to the specified form

Access: Admin session or API key with submissions:delete

## Request

```http
DELETE /api/admin/v1/forms/{id}/submissions/{submissionID}
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 204

```text
No response body.
```

## Parameters

- `id` (path, required).
- `submissionID` (path, required).

Documented response codes: 204, 401, 403, 404

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
