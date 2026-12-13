# GET /api/admin/v1/forms/{id}

Read a form including its current draft

Access: Admin session or API key with forms:read

## Request

```http
GET /api/admin/v1/forms/{id}
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 200 application/json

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

## Parameters

- `id` (path, required).

Documented response codes: 200, 401, 404, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
