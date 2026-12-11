# GET /api/v1/tags/{slug}/posts

List published posts with a tag

Access: Public when enabled, or API key · content:read

## Request

```http
GET /api/v1/tags/{slug}/posts?search=cafe+subma&per_page=1&sort=title
```

## Response · 200 application/json

```json
{
  "data": [
    {
      "locale": "en",
      "translations": [],
      "metadata": {},
      "id": "01a2639a-6b52-78a6-a1b2-6bbbc796767a",
      "title": "Public review",
      "slug": "public-review",
      "excerpt": "Café update",
      "content_html": "<p>Unique submarine launch</p>",
      "cover_image": null,
      "author": {
        "id": "01a2639a-6b50-7ecd-8b1f-0974e5679a58",
        "name": "Owner",
        "slug": "owner",
        "bio": null,
        "website": null,
        "location": null,
        "avatar": null
      },
      "categories": [
        {
          "id": "01a2639a-6b51-7b1b-9f79-110c299a91b0",
          "name": "News",
          "slug": "news"
        }
      ],
      "tags": [
        {
          "id": "01a2639a-6b52-715b-a7e1-d12776263613",
          "name": "Release",
          "slug": "release"
        }
      ],
      "featured": false,
      "seo": {
        "title": null,
        "description": null,
        "canonical_url": null,
        "og_image_url": null
      },
      "published_at": "2026-12-11T04:36:34Z",
      "updated_at": "2026-12-11T05:36:34Z"
    }
  ],
  "meta": {
    "page": 1,
    "per_page": 1,
    "total_items": 1,
    "total_pages": 1
  }
}
```

## Parameters

- `slug` (path, required).
- `page` (query, optional). 1-based page number. Defaults to 1; invalid/non-positive values fall back to 1.
- `per_page` (query, optional). Page size. Defaults to 20; capped at 100 (larger values are silently clamped).
- `category` (query, optional). Restrict to posts in the category with this slug. An unknown slug yields an empty page (not a 404 — a filter naming nothing simply matches nothing).
- `featured` (query, optional). Restrict to featured (`true`) or non-featured (`false`) posts. Any other value is ignored (no filter applied).
- `author` (query, optional). Restrict to posts by this author's user id.
- `sort` (query, optional). Sort order. Defaults to `-published_at` (newest first) for any missing/unrecognized value.
- `search` (query, optional). Search the title, excerpt and plain-text body of published posts. Every word must match a word prefix, ignoring case and common Latin accents. Search composes with the other filters and sort options. Blank input lists all matching posts. Input with no words or beyond 256 characters or 16 words returns an empty list.
- `locale` (query, optional). Restrict to posts in this BCP 47 language tag (case-insensitive; normalized to lowercase). A malformed tag yields an empty page (not a 404). Also accepted on category/tag/author post lists, feeds, and the sitemap.
- `q` (query, optional). Full-text search over post title, excerpt, and body plain text (SQLite FTS5, Porter stemming, prefix tokens). When set, results are ordered primarily by BM25 relevance (title weighted highest), then by the requested `sort`. Whitespace-separated terms are ANDed. A query that yields no usable tokens (empty or punctuation-only) returns an empty page. Only publicly-visible posts are searched.
- `view` (query, optional). Return compact archive cards with summary. The default response contains complete articles.

Documented response codes: 200, 404, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
