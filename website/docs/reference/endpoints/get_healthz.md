# GET /healthz

Liveness probe

Access: Public

## Request

```http
GET /healthz
```

## Response · 200 application/json

```json
{
  "status": "ok",
  "version": "0.1.0-test"
}
```

Documented response codes: 200

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
