# GET /api/admin/v1/forms/{id}/submissions

Read saved visitor responses with their corresponding form definitions

Access: Admin session or API key with submissions:read

## Request

```http
GET /api/admin/v1/forms/{id}/submissions
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 200 application/json

```json
{
  "submissions": [
    {
      "id": "01a2639a-6410-7101-ac66-b4abae2994f9",
      "form_id": "01a2639a-640d-7ca6-8d5b-3419be88ce1d",
      "created_at": "2026-12-11T05:36:32.272032Z",
      "schema": {
        "captcha_provider": "turnstile",
        "name": "Contact",
        "slug": "contact",
        "fields": [
          {
            "key": "email",
            "label": "Your email",
            "type": "email",
            "required": true
          }
        ],
        "submit_label": "Get in touch",
        "success_message": "Your message is on its way."
      },
      "values": {
        "email": "visitor@example.com"
      }
    }
  ],
  "total_items": 1,
  "page": 1,
  "per_page": 20
}
```

## Parameters

- `id` (path, required).
- `page` (query, optional). 1-based page number. Defaults to 1; invalid/non-positive values fall back to 1.
- `per_page` (query, optional). Page size. Defaults to 20; capped at 100 (larger values are silently clamped).

Documented response codes: 200, 401, 404, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
