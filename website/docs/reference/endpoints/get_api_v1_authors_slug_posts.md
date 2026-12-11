# GET /api/v1/authors/{slug}/posts

List published posts by an author

Access: Public when enabled, or API key · content:read

## Request

```http
GET /api/v1/authors/{slug}/posts
```

## Response · 200 application/json

```json
{
  "data": [
    {
      "locale": "en",
      "translations": [],
      "metadata": {},
      "id": "01a2639a-6b9a-7f1f-b097-872e8ee44c7e",
      "title": "Hello Authors",
      "slug": "hello-authors",
      "excerpt": "",
      "content_html": "",
      "cover_image": null,
      "author": {
        "id": "01a2639a-6b99-7874-8787-216889b68c72",
        "name": "Owner",
        "slug": "yunus",
        "bio": "Writes about tiny blogs.",
        "website": "https://example.com",
        "location": "Berlin",
        "avatar": null
      },
      "categories": [],
      "tags": [],
      "featured": false,
      "seo": {
        "title": null,
        "description": null,
        "canonical_url": null,
        "og_image_url": null
      },
      "published_at": "2026-12-11T05:35:34Z",
      "updated_at": "2026-12-11T05:36:34Z"
    }
  ],
  "meta": {
    "page": 1,
    "per_page": 20,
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
- `tag` (query, optional). Restrict to posts tagged with this slug. An unknown slug yields an empty page (not a 404).
- `featured` (query, optional). Restrict to featured (`true`) or non-featured (`false`) posts. Any other value is ignored (no filter applied).
- `locale` (query, optional). Restrict to posts in this BCP 47 language tag (case-insensitive; normalized to lowercase). A malformed tag yields an empty page (not a 404). Also accepted on category/tag/author post lists, feeds, and the sitemap.
- `sort` (query, optional). Sort order. Defaults to `-published_at` (newest first) for any missing/unrecognized value.
- `q` (query, optional). Full-text search over post title, excerpt, and body plain text (SQLite FTS5, Porter stemming, prefix tokens). When set, results are ordered primarily by BM25 relevance (title weighted highest), then by the requested `sort`. Whitespace-separated terms are ANDed. A query that yields no usable tokens (empty or punctuation-only) returns an empty page. Only publicly-visible posts are searched.
- `search` (query, optional). Search the title, excerpt and plain-text body of published posts. Every word must match a word prefix, ignoring case and common Latin accents. Search composes with the other filters and sort options. Blank input lists all matching posts. Input with no words or beyond 256 characters or 16 words returns an empty list.
- `view` (query, optional). Return compact archive cards with summary. The default response contains complete articles.

Documented response codes: 200, 404, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
