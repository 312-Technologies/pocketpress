# GET /api/v1/forms/{slug}

Load the current published form for the hosted page or a headless frontend

Access: Public when enabled, or API key · content:read

## Request

```http
GET /api/v1/forms/{slug}
```

## Response · 200 application/json

```json
{
  "data": {
    "name": "Contact",
    "slug": "contact",
    "fields": [
      {
        "key": "text",
        "label": "Name",
        "type": "text",
        "required": false,
        "step_id": "contact",
        "placeholder": "Your name",
        "help_text": "Enter your full name.",
        "min_length": 1,
        "max_length": 100,
        "width": "half",
        "new_row": true
      },
      {
        "key": "email",
        "label": "Email address",
        "type": "email",
        "required": true,
        "step_id": "contact"
      },
      {
        "key": "tel",
        "label": "Telephone",
        "type": "tel",
        "required": false,
        "step_id": "contact"
      },
      {
        "key": "url",
        "label": "Website",
        "type": "url",
        "required": false,
        "step_id": "contact"
      },
      {
        "key": "number",
        "label": "Team size",
        "type": "number",
        "required": false,
        "step_id": "contact",
        "min": 1,
        "max": 100
      },
      {
        "key": "select",
        "label": "Topic",
        "type": "select",
        "required": false,
        "step_id": "message",
        "options": [
          "Support",
          "Feedback"
        ]
      },
      {
        "key": "radio",
        "label": "Contact method",
        "type": "radio",
        "required": false,
        "step_id": "message",
        "options": [
          "Email",
          "Phone"
        ]
      },
      {
        "key": "checkbox",
        "label": "Send updates",
        "type": "checkbox",
        "required": false,
        "step_id": "message"
      },
      {
        "key": "date",
        "label": "Preferred date",
        "type": "date",
        "required": false,
        "step_id": "message"
      },
      {
        "key": "textarea",
        "label": "Message",
        "type": "textarea",
        "required": false,
        "step_id": "message"
      }
    ],
    "steps": [
      {
        "id": "contact",
        "title": "About you",
        "description": "How can we reach you?"
      },
      {
        "id": "message",
        "title": "Your message"
      }
    ],
    "submit_label": "Send",
    "success_message": "Thanks for writing."
  }
}
```

## Parameters

- `slug` (path, required).

Documented response codes: 200, 404, 503, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
