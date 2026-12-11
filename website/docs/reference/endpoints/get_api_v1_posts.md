# GET /api/v1/posts

List published posts

Access: Public when enabled, or API key · content:read

## Request

```http
GET /api/v1/posts?page=1&per_page=20&view=summary
```

## Response · 200 application/json

```json
{
  "data": [
    {
      "id": "01a2639a-4ae6-70bf-99b6-b68c4040fd28",
      "title": "Hello",
      "slug": "hello",
      "excerpt": "",
      "published_at": "2026-12-11T05:36:25Z",
      "cover_image": null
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

- `page` (query, optional). 1-based page number. Defaults to 1; invalid/non-positive values fall back to 1.
- `per_page` (query, optional). Page size. Defaults to 20; capped at 100 (larger values are silently clamped).
- `category` (query, optional). Restrict to posts in the category with this slug. An unknown slug yields an empty page (not a 404 — a filter naming nothing simply matches nothing).
- `tag` (query, optional). Restrict to posts tagged with this slug. An unknown slug yields an empty page (not a 404).
- `featured` (query, optional). Restrict to featured (`true`) or non-featured (`false`) posts. Any other value is ignored (no filter applied).
- `author` (query, optional). Restrict to posts by this author's user id.
- `sort` (query, optional). Sort order. Defaults to `-published_at` (newest first) for any missing/unrecognized value.
- `search` (query, optional). Search the title, excerpt and plain-text body of published posts. Every word must match a word prefix, ignoring case and common Latin accents. Search composes with the other filters and sort options. Blank input lists all matching posts. Input with no words or beyond 256 characters or 16 words returns an empty list.
- `locale` (query, optional). Restrict to posts in this BCP 47 language tag (case-insensitive; normalized to lowercase). A malformed tag yields an empty page (not a 404). Also accepted on category/tag/author post lists, feeds, and the sitemap.
- `q` (query, optional). Full-text search over post title, excerpt, and body plain text (SQLite FTS5, Porter stemming, prefix tokens). When set, results are ordered primarily by BM25 relevance (title weighted highest), then by the requested `sort`. Whitespace-separated terms are ANDed. A query that yields no usable tokens (empty or punctuation-only) returns an empty page. Only publicly-visible posts are searched.
- `view` (query, optional). Return compact archive cards with summary. The default response contains complete articles.

Documented response codes: 200, 404, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
