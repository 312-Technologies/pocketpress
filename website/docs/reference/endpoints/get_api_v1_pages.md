# GET /api/v1/pages

List published standalone pages

Access: Public when enabled, or API key · content:read

## Request

```http
GET /api/v1/pages
```

## Response · 200 application/json

```json
{
  "data": [
    {
      "locale": "en",
      "translations": [],
      "metadata": {},
      "id": "01a2639a-6457-76a7-a1cc-041eb4bb970f",
      "title": "page",
      "slug": "page",
      "excerpt": "",
      "content_html": "<p>Before</p><iframe src=\"/f/contact\" title=\"Public &lt;Contact&gt; &amp; team\" loading=\"lazy\" width=\"100%\" height=\"620\" style=\"border:0\"></iframe><pre><code>[form slug=&#34;contact&#34;]</code></pre><p>After</p>",
      "cover_image": null,
      "author": {
        "id": "01a2639a-6449-794a-a13f-e3eebba9cf2d",
        "name": "Owner",
        "slug": "owner",
        "bio": null,
        "website": null,
        "location": null,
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
      "published_at": "2026-12-11T05:36:32Z",
      "updated_at": "2026-12-11T05:36:32Z"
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
- `author` (query, optional). Restrict to posts by this author's user id.
- `sort` (query, optional). Sort order. Defaults to `-published_at` (newest first) for any missing/unrecognized value.
- `search` (query, optional). Search the title, excerpt and plain-text body of published posts. Every word must match a word prefix, ignoring case and common Latin accents. Search composes with the other filters and sort options. Blank input lists all matching posts. Input with no words or beyond 256 characters or 16 words returns an empty list.
- `locale` (query, optional). Restrict to posts in this BCP 47 language tag (case-insensitive; normalized to lowercase). A malformed tag yields an empty page (not a 404). Also accepted on category/tag/author post lists, feeds, and the sitemap.
- `q` (query, optional). Full-text search over post title, excerpt, and body plain text (SQLite FTS5, Porter stemming, prefix tokens). When set, results are ordered primarily by BM25 relevance (title weighted highest), then by the requested `sort`. Whitespace-separated terms are ANDed. A query that yields no usable tokens (empty or punctuation-only) returns an empty page. Only publicly-visible posts are searched.
- `view` (query, optional). Return compact archive cards with summary. The default response contains complete articles.

Documented response codes: 200, 404, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
