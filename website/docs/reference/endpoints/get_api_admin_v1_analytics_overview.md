# GET /api/admin/v1/analytics/overview

Read visitor totals, chart points and traffic breakdowns

Access: Admin session or API key with analytics:read

## Request

```http
GET /api/admin/v1/analytics/overview?range=7d&path=%2Fblog%2Fhello
Authorization: Bearer EXAMPLE_API_KEY
```

## Response · 200 application/json

```json
{
  "current": {
    "views": 1,
    "visitors": 1,
    "sessions": 1,
    "bounces": 1
  },
  "previous": {
    "views": 0,
    "visitors": 0,
    "sessions": 0,
    "bounces": 0
  },
  "online": 1,
  "points": [
    {
      "views": 0,
      "visitors": 0,
      "sessions": 0,
      "bounces": 0,
      "at": 1796515200000
    },
    {
      "views": 0,
      "visitors": 0,
      "sessions": 0,
      "bounces": 0,
      "at": 1796601600000
    },
    {
      "views": 0,
      "visitors": 0,
      "sessions": 0,
      "bounces": 0,
      "at": 1796688000000
    },
    {
      "views": 0,
      "visitors": 0,
      "sessions": 0,
      "bounces": 0,
      "at": 1796774400000
    },
    {
      "views": 0,
      "visitors": 0,
      "sessions": 0,
      "bounces": 0,
      "at": 1796860800000
    },
    {
      "views": 0,
      "visitors": 0,
      "sessions": 0,
      "bounces": 0,
      "at": 1796947200000
    },
    {
      "views": 1,
      "visitors": 1,
      "sessions": 1,
      "bounces": 1,
      "at": 1797033600000
    }
  ],
  "panels": {
    "path": [
      {
        "key": "/blog/hello",
        "label": "/blog/hello",
        "views": 1,
        "visitors": 1
      }
    ],
    "referrer": [
      {
        "key": "search.example",
        "label": "search.example",
        "views": 1,
        "visitors": 1
      }
    ],
    "country": [
      {
        "key": "Unknown",
        "label": "Unknown",
        "views": 1,
        "visitors": 1
      }
    ],
    "device": [
      {
        "key": "Desktop",
        "label": "Desktop",
        "views": 1,
        "visitors": 1
      }
    ],
    "browser": [
      {
        "key": "Chrome",
        "label": "Chrome",
        "views": 1,
        "visitors": 1
      }
    ],
    "os": [
      {
        "key": "Other",
        "label": "Other",
        "views": 1,
        "visitors": 1
      }
    ],
    "content": [
      {
        "key": "01a2639a-5a37-755b-a03f-e90ea3d4367c",
        "label": "Hello",
        "views": 1,
        "visitors": 1,
        "kind": "post"
      }
    ],
    "kind": [
      {
        "key": "post",
        "label": "post",
        "views": 1,
        "visitors": 1
      }
    ],
    "language": [
      {
        "key": "en",
        "label": "en",
        "views": 1,
        "visitors": 1
      }
    ]
  }
}
```

Combine exact panel keys to filter all metrics. The previous window covers the same elapsed time. Visitors are daily estimates. Each panel returns at most 100 rows.

## Parameters

- `range` (query, optional). 24 hourly points or 7 or 30 daily points, including the current partial bucket.
- `path` (query, optional). Normalized page path, such as /blog/hello. Use the exact panel key.
- `referrer` (query, optional). Referring hostname or Direct. Use the exact panel key.
- `country` (query, optional). Two-letter country code or Unknown. Use the exact panel key.
- `device` (query, optional). Desktop, Mobile or Tablet. Use the exact panel key.
- `browser` (query, optional). Browser family, such as Chrome. Use the exact panel key.
- `os` (query, optional). Operating system, such as Android. Use the exact panel key.
- `content` (query, optional). Published content ID. Use the exact panel key.
- `kind` (query, optional). Content type, post or page. Use the exact panel key.
- `language` (query, optional). Published entry locale, such as en. Use the exact panel key.

Documented response codes: 200, 400, 500, 401

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
