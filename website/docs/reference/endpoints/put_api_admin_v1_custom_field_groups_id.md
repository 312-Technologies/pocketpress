# PUT /api/admin/v1/custom-field-groups/{id}

PUT /api/admin/v1/custom-field-groups/{id}

Access: Owner session or API key with templates:write

## Request

```http
PUT /api/admin/v1/custom-field-groups/{id}
Cookie: pp_session=EXAMPLE_SESSION
Content-Type: application/json

{
  "fields": [
    {
      "key": "cta",
      "label": "CTA",
      "required": true,
      "type": "text"
    }
  ],
  "kind": "both",
  "name": "cta"
}
```

## Response · 200 application/json

```json
{
  "group": {
    "id": "01a2639a-72a7-79b0-94cc-b9206bf55aed",
    "name": "cta",
    "kind": "both",
    "fields": [
      {
        "key": "cta",
        "label": "CTA",
        "type": "text",
        "required": true
      }
    ]
  }
}
```

## Parameters

- `id` (path, required).

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
