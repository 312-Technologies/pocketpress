# GET /api/admin/v1/backups/{name}

GET /api/admin/v1/backups/{name}

Access: Owner session or API key with backups:download

## Request

```http
GET /api/admin/v1/backups/{name}
Authorization: Bearer EXAMPLE_API_KEY
```

## Response · 200 application/zip

```text
Binary application/zip bytes
```

## Parameters

- `name` (path, required).

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
