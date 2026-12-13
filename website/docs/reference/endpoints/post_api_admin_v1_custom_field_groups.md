# POST /api/admin/v1/custom-field-groups

POST /api/admin/v1/custom-field-groups

Access: Owner session or API key with templates:write

## Request

```http
POST /api/admin/v1/custom-field-groups
Cookie: pp_session=EXAMPLE_SESSION
Content-Type: application/json

{
  "fields": [
    {
      "key": "password",
      "label": "Password",
      "type": "password"
    },
    {
      "key": "accent",
      "label": "Accent",
      "type": "color_picker"
    },
    {
      "key": "media",
      "label": "Gallery",
      "type": "gallery"
    },
    {
      "key": "target",
      "label": "Page Link",
      "type": "page_link"
    },
    {
      "key": "sizes",
      "label": "Sizes",
      "options": [
        "Small",
        "Large"
      ],
      "type": "checkbox"
    },
    {
      "key": "priority",
      "label": "Priority",
      "max": 10,
      "min": 0,
      "step": 2,
      "type": "range"
    },
    {
      "fields": [
        {
          "key": "email",
          "label": "Email",
          "required": true,
          "type": "email"
        }
      ],
      "key": "rows",
      "label": "Contacts",
      "type": "repeater"
    },
    {
      "key": "layout",
      "label": "Layout",
      "layouts": [
        {
          "fields": [
            {
              "key": "headline",
              "label": "Headline",
              "type": "text"
            },
            {
              "key": "picture",
              "label": "Picture",
              "type": "media"
            },
            {
              "key": "internal",
              "label": "Internal",
              "type": "password"
            }
          ],
          "key": "featured",
          "label": "Featured"
        }
      ],
      "type": "flexible_content"
    },
    {
      "instructions": "For editors.",
      "key": "notice",
      "label": "Notice",
      "type": "message"
    },
    {
      "key": "body",
      "label": "Body",
      "type": "wysiwyg"
    }
  ],
  "kind": "both",
  "name": "Team settings"
}
```

## Response · 201 application/json

```json
{
  "group": {
    "id": "01a2639a-6273-78a2-a258-7cf1ba469ed5",
    "name": "Team settings",
    "kind": "both",
    "fields": [
      {
        "key": "password",
        "label": "Password",
        "type": "password",
        "required": false
      },
      {
        "key": "accent",
        "label": "Accent",
        "type": "color_picker",
        "required": false
      },
      {
        "key": "media",
        "label": "Gallery",
        "type": "gallery",
        "required": false
      },
      {
        "key": "target",
        "label": "Page Link",
        "type": "page_link",
        "required": false
      },
      {
        "key": "sizes",
        "label": "Sizes",
        "type": "checkbox",
        "required": false,
        "options": [
          "Small",
          "Large"
        ]
      },
      {
        "key": "priority",
        "label": "Priority",
        "type": "range",
        "required": false,
        "min": 0,
        "max": 10,
        "step": 2
      },
      {
        "key": "rows",
        "label": "Contacts",
        "type": "repeater",
        "required": false,
        "fields": [
          {
            "key": "email",
            "label": "Email",
            "type": "email",
            "required": true
          }
        ]
      },
      {
        "key": "layout",
        "label": "Layout",
        "type": "flexible_content",
        "required": false,
        "layouts": [
          {
            "key": "featured",
            "label": "Featured",
            "fields": [
              {
                "key": "headline",
                "label": "Headline",
                "type": "text",
                "required": false
              },
              {
                "key": "picture",
                "label": "Picture",
                "type": "media",
                "required": false
              },
              {
                "key": "internal",
                "label": "Internal",
                "type": "password",
                "required": false
              }
            ]
          }
        ]
      },
      {
        "key": "notice",
        "label": "Notice",
        "type": "message",
        "required": false,
        "instructions": "For editors."
      },
      {
        "key": "body",
        "label": "Body",
        "type": "wysiwyg",
        "required": false
      }
    ]
  }
}
```

Documented response codes: 201, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
