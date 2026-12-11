# GET /api/admin/v1/backups/{name}

GET /api/admin/v1/backups/{name}

Access: Owner session

## Request

```http
GET /api/admin/v1/backups/{name}
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 200 application/zip

```text
Binary application/zip bytes
```

## Parameters

- `name` (path, required).

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
