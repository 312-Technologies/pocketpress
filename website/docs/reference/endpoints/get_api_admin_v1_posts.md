# GET /api/admin/v1/posts

GET /api/admin/v1/posts

Access: Admin session or API key with draft:read

## Request

```http
GET /api/admin/v1/posts
Authorization: Bearer EXAMPLE_API_KEY
```

## Response · 200 application/json

```json
{
  "meta": {
    "page": 1,
    "per_page": 20,
    "total_items": 3,
    "total_pages": 1
  },
  "posts": [
    {
      "locale": "en",
      "review_status": "none",
      "review_note": "",
      "reviewed_by": null,
      "reviewed_at": null,
      "submitted_for_review_at": null,
      "id": "01a2639a-4de2-73e4-86c9-28895fd1ae27",
      "title": "Gamma",
      "slug": "gamma",
      "status": "draft",
      "excerpt": "",
      "featured": false,
      "author": {
        "id": "01a2639a-4dde-7367-836e-0b195e8af953",
        "name": "Owner",
        "slug": "owner"
      },
      "categories": [],
      "tags": [],
      "cover_image": null,
      "og_image": null,
      "scheduled_for": null,
      "published_at": null,
      "created_at": "2026-12-11T05:36:26Z",
      "updated_at": "2026-12-11T05:36:26Z"
    },
    {
      "locale": "en",
      "review_status": "none",
      "review_note": "",
      "reviewed_by": null,
      "reviewed_at": null,
      "submitted_for_review_at": null,
      "id": "01a2639a-4de1-781e-a7d7-f9600778b0ad",
      "title": "Beta",
      "slug": "beta",
      "status": "archived",
      "excerpt": "",
      "featured": false,
      "author": {
        "id": "01a2639a-4dde-7367-836e-0b195e8af953",
        "name": "Owner",
        "slug": "owner"
      },
      "categories": [],
      "tags": [],
      "cover_image": null,
      "og_image": null,
      "scheduled_for": null,
      "published_at": null,
      "created_at": "2026-12-11T05:36:26Z",
      "updated_at": "2026-12-11T05:36:26Z"
    },
    {
      "locale": "en",
      "review_status": "none",
      "review_note": "",
      "reviewed_by": null,
      "reviewed_at": null,
      "submitted_for_review_at": null,
      "id": "01a2639a-4de0-756e-976c-1337e1550722",
      "title": "Alpha",
      "slug": "alpha",
      "status": "draft",
      "excerpt": "",
      "featured": false,
      "author": {
        "id": "01a2639a-4dde-7367-836e-0b195e8af953",
        "name": "Owner",
        "slug": "owner"
      },
      "categories": [
        {
          "id": "01a2639a-4ddf-7655-ba3d-e3391cc24a92",
          "name": "News",
          "slug": "news"
        }
      ],
      "tags": [],
      "cover_image": null,
      "og_image": null,
      "scheduled_for": null,
      "published_at": null,
      "created_at": "2026-12-11T05:36:26Z",
      "updated_at": "2026-12-11T05:36:26Z"
    }
  ]
}
```

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
