# POST /api/v1/analytics/collect

Record a page view from the configured frontend

Access: Configured frontend origin

## Request

```http
POST /api/v1/analytics/collect
Origin: https://example.com
User-Agent: Mozilla/5.0 Chrome/131.0
Content-Type: text/plain

{"id":"0ca7924bd01541688ebdf12ecb6eb764","path":"/blog/hello","referrer":"search.example","content_id":"01a2639a-5a37-755b-a03f-e90ea3d4367c"}
```

## Response · 204

```text
No response body.
```

Load /analytics.js once per site. The tracker sends a JSON string as text/plain without cookies. Maximum body size is 2048 bytes. DNT, GPC, bots, prefetch and missing user agents are ignored. The origin must match even when the public Content API is enabled.

## Parameters

- `Origin` (header, required). Exact frontend origin from Analytics settings.

Documented response codes: 204, 400, 403, 429, 500

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
