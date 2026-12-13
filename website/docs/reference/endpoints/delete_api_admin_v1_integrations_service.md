# DELETE /api/admin/v1/integrations/{service}

Disconnect a provider

Access: Owner session or API key with integrations:write

## Request

```http
DELETE /api/admin/v1/integrations/{service}
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 204

```text
No response body.
```

## Parameters

- `service` (path, required).

Documented response codes: 204, 400, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
