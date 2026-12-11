# Content API and webhooks for your blog

Fetch published articles with REST or TypeScript, paginate a blog archive and notify your frontend of editorial changes with signed webhooks.

```
GET /api/v1/posts?view=summary&page=1
GET /api/v1/posts/{slug}?include=blocks
GET /api/v1/pages/{slug}
```

## Build an archive and article route

Fetch a page of entries for the archive and read pagination from meta. Use the summary view for compact cards, then fetch the individual article by slug for its full body, author and SEO metadata.

## Choose how your frontend reads content

A public blog can enable anonymous reads. For a private integration, use a scoped API key from a server-side environment. The TypeScript SDK wraps the same HTTP endpoints.

## Refresh content after publication

Configure a webhook for the events your frontend uses. Verify the signature before rebuilding a page or clearing a cache. Failed deliveries can be retried without asking an editor to publish the entry again.

[Browse the API Reference](https://pocketpress.312.sh/docs/reference/) · [Agents & MCP](https://pocketpress.312.sh/features/agents-and-mcp/index.md)
