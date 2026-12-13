# GET /api/admin/v1/forms

List forms with their drafts and published definitions

Access: Admin session or API key with forms:read

## Request

```http
GET /api/admin/v1/forms
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 200 application/json

```json
{
  "forms": [
    {
      "id": "01a2639a-64c1-7222-9630-7303bdc20799",
      "draft": {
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
      "created_at": "2026-12-11T05:36:32.449137Z",
      "updated_at": "2026-12-11T05:36:32.449137Z",
      "published_at": null,
      "submission_count": 0
    }
  ]
}
```

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
