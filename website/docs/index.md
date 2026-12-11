Developer documentation · v0.1.0-beta.11

# Content API

Write in PocketPress and render the result on your own site. Your frontend can read published content from any PocketPress instance over HTTP.

[Browse API Reference →](https://pocketpress.312.sh/docs/reference/index.md)

## Make your first request

Finish setup, enable the public API under **Settings → General**, and publish a post. Replace the local address below with your PocketPress URL if you host it elsewhere.

```bash
export POCKETPRESS_URL=http://localhost:8090
curl -fsS "$POCKETPRESS_URL/api/v1/posts?per_page=5"
```

The response contains a `data` array and pagination in `meta`. A new blog with no published posts returns an empty list.

```json
{
  "data": [],
  "meta": { "page": 1, "per_page": 5, "total_items": 0, "total_pages": 0 }
}
```

## Read posts and pages

Fetch a post by its published slug. In a server-side JavaScript module, use the same instance URL as in the first request.

```javascript
const base = process.env.POCKETPRESS_URL;
const url = new URL("/api/v1/posts", base);
url.searchParams.set("per_page", "5");
const list = await fetch(url);
if (!list.ok) throw new Error(`Post list failed (${list.status})`);
const { data: posts } = await list.json();

if (posts.length) {
  const slug = encodeURIComponent(posts[0].slug);
  const res = await fetch(new URL(`/api/v1/posts/${slug}`, base));
  if (!res.ok) throw new Error(`Post lookup failed (${res.status})`);
  const { data: post } = await res.json();
  console.log(post.title, post.content_html);
}
```

Use `/api/v1/pages` for standalone pages. For a post archive, start at `page=1` and continue up to `meta.total_pages`. The default page size is 20 and the maximum is 100.

Search posts with `?q=release`, filter by category or tag slug with `?category=journal` or `?tag=design`, and sort by newest first with `?sort=-published_at`.

Every post and page detail includes the complete plain-text body in `data.content_text` and sanitized HTML in `data.content_html`. Paragraphs in plain text are separated by a blank line. Use `excerpt` for a short introduction.

Read the entry’s `kind`, title, slug, author, cover image, categories, tags and featured flag alongside `created_at`, `published_at` and `updated_at`. `seo` holds the title, description, canonical URL, Open Graph image and optional `noindex` flag. Use `locale` and `translations` for language navigation, `metadata` for arbitrary page data and `custom_fields` for fields configured for public delivery.

## Render content blocks

PocketPress uses Lexical to power its post and page editor. A heading, a paragraph, or an image is a block you can render with your own frontend components.

Add `?include=blocks` to a post or page detail request. The `data.blocks` array follows the editor’s top-to-bottom order. Walk `children` to read formatted text, links and nested lists.

```bash
curl -fsS "$POCKETPRESS_URL/api/v1/posts/release-notes?include=blocks"
```

For a heading followed by a paragraph, the `blocks` field looks like this:

```json
[
  { "type": "heading", "tag": "h2", "version": 1, "children": [
    { "type": "text", "version": 1, "format": 0, "text": "Release notes" }
  ] },
  { "type": "paragraph", "version": 1, "children": [
    { "type": "text", "version": 1, "format": 1, "text": "First update." }
  ] }
]
```

Switch on `type` to choose a frontend component. Headings carry `tag`, images carry `src` and `altText`, links carry `url`, and forms carry `slug`. Lexical text formatting is a bitmask, so `format & 1` detects bold text. Render text as text nodes.

The same option works for authorized post and page previews. With the SDK, use `blog.posts.get(slug, { includeBlocks: true })`. For older HTML imports, PocketPress converts the markup it recognizes. Use `content_html` when you need the full sanitized HTML.

## Render a published form

A Lexical `form-embed` block carries a `slug`. Use that slug to read the published definition. The response includes every field in designer order.

```javascript
const url = new URL("/api/v1/forms/" + encodeURIComponent(block.slug), base);
const res = await fetch(url);
if (!res.ok) throw new Error("Form unavailable");
const { data: form } = await res.json();
for (const field of form.fields) {
  console.log(field.key, field.type, field.label, field.required);
}
```

Use `type` to render text, textarea, email, telephone (`tel`), URL, number, date, checkbox, select or radio controls. Select and radio fields carry ordered `options`. Optional attributes include `placeholder`, `help_text`, numeric bounds (`min`, `max`), length limits (`min_length`, `max_length`) and layout (`width`, `new_row`).

For multi-step forms, follow `steps` in order and match each field’s `step_id`. Use `submit_label` on the button and `success_message` after submission. When configured, `captcha_provider` and `captcha_site_key` identify the public widget. Send answers keyed by `field.key` to the form’s submissions endpoint. [See the complete ten-field example →](https://pocketpress.312.sh/docs/reference/#get_api_v1_forms_slug)

## Access and previews

Public reads work without a key. For browser requests from a different origin, add your frontend origin to the CORS allowlist. For a private blog, create a `content:read` key in **Settings → API keys** and use it in your frontend’s server environment.

```bash
curl -fsS "$POCKETPRESS_URL/api/v1/posts" \
  -H "Authorization: Bearer $POCKETPRESS_API_KEY"
```

To preview a draft, use the short-lived token issued for that post or page. From your server, request `/api/v1/preview/posts/{slug}?token=…` or the corresponding `preview/pages` route. Preview responses use `Cache-Control: no-store`.

A `404` with `error.code` set to `api_disabled` means the public API is off or setup is incomplete. A `401` on a preview can mean the token expired. Generate a fresh preview from the editor.

## Use the TypeScript SDK

From a checkout of [v0.1.0-beta.11](https://github.com/312-Technologies/pocketpress/tree/v0.1.0-beta.11), build and pack the SDK. Then install the resulting tarball in your frontend project.

```bash
npm ci --prefix sdk
npm run build --prefix sdk
npm pack ./sdk --pack-destination ./sdk
```

```typescript
import { createPocketPressClient } from "@pocketpress/sdk";

const blog = createPocketPressClient({ baseUrl: process.env.POCKETPRESS_URL! });
const { data: posts } = await blog.posts.list({ page: 1 });
```

Follow the [frontend integration guide](https://github.com/312-Technologies/pocketpress/blob/v0.1.0-beta.11/docs/integration.md) for framework examples.

## Endpoint reference

[Browse all endpoints with request and response examples ↗](https://pocketpress.312.sh/docs/reference/).

Append these paths to `/api/v1` on your instance. Use the [OpenAPI specification ↗](https://github.com/312-Technologies/pocketpress/blob/v0.1.0-beta.11/api/openapi.yaml) for request schemas and response fields.

GET /posts · /pages
:   List published content. Append `/{slug}` to read one entry.

GET /authors · /categories · /tags
:   Browse authors and terms. Append `/{slug}/posts` for the associated post archive.

GET /preview/posts/{slug} · /preview/pages/{slug}
:   Read an authorized draft preview.

GET /forms/{slug}
:   Read a published form and its field definitions.

POST /forms/{slug}/submissions
:   Submit answers in a JSON `values` object keyed by field name. Include `captcha_token` when the form requires it.

GET /feed.rss · /feed.atom · /sitemap.xml
:   Link readers to a feed or give search engines the sitemap URL.
