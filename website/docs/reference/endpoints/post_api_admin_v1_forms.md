# POST /api/admin/v1/forms

Create a draft form

Access: Admin session or API key with forms:write

## Request

```http
POST /api/admin/v1/forms
Cookie: pp_session=EXAMPLE_SESSION
Content-Type: application/json

{
  "captcha_provider": "hcaptcha",
  "fields": [
    {
      "key": "email",
      "label": "Your email",
      "required": true,
      "type": "email"
    }
  ],
  "name": "Contact",
  "slug": "contact",
  "submit_label": "Get in touch",
  "success_message": "Your message is on its way."
}
```

## Response · 201 application/json

```json
{
  "form": {
    "id": "01a2639a-640d-7ca6-8d5b-3419be88ce1d",
    "draft": {
      "captcha_provider": "hcaptcha",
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
    "published": null,
    "slug_locked": false,
    "created_at": "2026-12-11T05:36:32.269827Z",
    "updated_at": "2026-12-11T05:36:32.269827Z",
    "published_at": null,
    "submission_count": 0
  }
}
```

Documented response codes: 201, 400, 401, 403, 409, 413, 415

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
