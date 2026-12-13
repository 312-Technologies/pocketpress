# POST /api/admin/v1/forms/{id}/publish

Publish the current draft, replacing any live definition

Access: Admin session or API key with forms:write

## Request

```http
POST /api/admin/v1/forms/{id}/publish
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 200 application/json

```json
{
  "form": {
    "id": "01a2639a-640d-7ca6-8d5b-3419be88ce1d",
    "draft": {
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
    "published": {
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
    "slug_locked": true,
    "created_at": "2026-12-11T05:36:32.269827Z",
    "updated_at": "2026-12-11T05:36:32.271089Z",
    "published_at": "2026-12-11T05:36:32.271089Z",
    "submission_count": 0
  }
}
```

## Parameters

- `id` (path, required).

Documented response codes: 200, 400, 401, 403, 404

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
