# Blog SEO, feeds and content imports

Bring existing articles into PocketPress, deliver search metadata to your frontend and connect RSS, Atom and sitemap URLs to your blog.

```
GET /api/v1/posts/{slug}
GET /api/v1/feed.xml
GET /api/v1/atom.xml
GET /api/v1/sitemap.xml
```

## Bring an existing archive across

Import content from Markdown, Ghost or WordPress as drafts. Review the imported entries and their slugs before publishing, especially when readers already have links to the old site.

## Carry article metadata into the frontend

Read the SEO title, description, canonical URL, social image and optional noindex flag from each post or page. Apply those values to the HTML head of the corresponding public article.

## Keep readers and crawlers on the right domain

Link to the RSS or Atom feed from the blog. Serve the sitemap on the public-facing domain when PocketPress runs on a separate host. When an entry changes slug, use the redirect lookup to send visitors to its new address.

[Connect feeds and the sitemap](https://pocketpress.312.sh/docs/guides/docs/integration.md#feeds-and-sitemap) · [Posts & pages](https://pocketpress.312.sh/features/posts-and-pages/index.md)
