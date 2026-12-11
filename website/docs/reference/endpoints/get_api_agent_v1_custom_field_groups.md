# GET /api/agent/v1/custom-field-groups

GET /api/agent/v1/custom-field-groups

Access: Agent key · content:read

## Request

```http
GET /api/agent/v1/custom-field-groups
Authorization: Bearer EXAMPLE_AGENT_KEY
```

## Response · 200 application/json

```json
{
  "groups": [
    {
      "id": "01a2639a-7211-7c5c-a344-bc1cba3257c3",
      "name": "Hero",
      "kind": "page",
      "fields": [
        {
          "key": "headline",
          "label": "Headline",
          "type": "text",
          "required": true
        },
        {
          "key": "show_cta",
          "label": "Show CTA",
          "type": "boolean",
          "required": false,
          "default": false
        },
        {
          "key": "hero_image",
          "label": "Hero image",
          "type": "media",
          "required": false
        },
        {
          "key": "serial",
          "label": "Serial number",
          "type": "number",
          "required": false
        }
      ]
    }
  ]
}
```

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
