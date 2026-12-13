Developer documentation · v0.1.0-beta.11+132faf6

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

## Choose a language

Start with [GET /api/v1/locales](https://pocketpress.312.sh/docs/reference/#get_api_v1_locales). Read `data.default_locale` and build a language switcher from `data.languages`. Each entry has a code, display label and text direction. Use its site title and description when present. A single-language blog returns only the default language.

```javascript
const res = await fetch(new URL("/api/v1/locales", base));
if (!res.ok) throw new Error("Cannot load languages");
const { data } = await res.json();
const locale = data.languages.find(item => item.code === "tr")?.code
  ?? data.default_locale;
const url = new URL("/api/v1/posts", base);
url.searchParams.set("locale", locale);
const page = await fetch(url);
if (!page.ok) throw new Error("Cannot load posts");
const { data: entries } = await page.json();
```

Use the same filter for pages. To switch languages on a detail page, follow the published `translations` for that entry. A translation can have a different slug. Owners can change the default, available languages and localized site settings in [site settings](https://pocketpress.312.sh/docs/reference/#patch_api_admin_v1_settings).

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

### Link articles in a series

In the editor, choose **Bookmark card** or type `/bookmark`. Search published posts or enter a link. The post URL template in Settings fills in the address when available. Choose a previous, next or overview label, or write your own. Select the inserted card to edit or remove it.

```json
{
  "type": "bookmark",
  "version": 1,
  "label": "Next part",
  "title": "Designing the first screen",
  "description": "A practical guide to empty states.",
  "url": "/blog/first-screen"
}
```

Render the card as a link with the title as its accessible name. The label and description can be empty. Check that the URL is present and safe before linking. The card stores a snapshot, so update it if the destination changes. HTML consumers can style `aside.pp-bookmark`.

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

## Measure reader traffic

Analytics is off by default. In **Analytics → Settings**, the site owner can enable collection and set the exact public origin, such as `https://example.com`. Add this script once to the shared head of your reader site. Replace the host with your PocketPress instance.

```html
<script defer crossorigin="anonymous" src="https://press.example.com/analytics.js"></script>
```

The tracker follows browser navigation, including client-side route changes. Content API requests alone never count as visits. For custom routes, set `data-pp-content-id` on the article to the published entry ID. Omit the script on private pages.

The [collector](https://pocketpress.312.sh/docs/reference/#post_api_v1_analytics_collect) checks the frontend origin. A 204 response can also mean the event was filtered or already counted. Admin reports accept a signed-in session or a server-side key with `analytics:read`. Keep session cookies out of frontend code.

```http
GET /api/admin/v1/analytics/overview?range=7d&path=%2Fblog%2Fhello HTTP/1.1
Cookie: pp_session=EXAMPLE_SESSION
```

Choose `24h`, `7d` or `30d`. Compare `current` and `previous`, chart `points` and use the exact keys in `panels` to filter both [overview](https://pocketpress.312.sh/docs/reference/#get_api_admin_v1_analytics_overview) and [realtime](https://pocketpress.312.sh/docs/reference/#get_api_admin_v1_analytics_realtime). Online counts cover the last five minutes. See the [Analytics guide](https://pocketpress.312.sh/docs/guides/docs/analytics.md) for visitor estimates, retention and proxy configuration.

## Publish or save a draft

Review is optional and off by default. In the editor, **Publish** saves and publishes a new entry in one click. **Update** publishes edits to a live entry. **Save draft** keeps the public version unchanged.

In **Settings → API keys**, choose **Publisher** and create a key. Store it as `POCKETPRESS_API_KEY` on your server. To grant only the actions below, select `draft:write` and `content:publish`. Add `draft:read` to list or retrieve drafts. Existing read keys keep their original permissions.

```bash
base="$POCKETPRESS_URL/api/admin/v1"
auth="Authorization: Bearer $POCKETPRESS_API_KEY"
curl -fsS "$base/posts" -H "$auth" -H 'Content-Type: application/json' \
  -d '{"kind":"post","title":"First update","content_html":"<p>Hello!</p>"}'
```

Use `"kind":"page"` for a page. Both start as drafts. Set `POST_ID` to the returned `post.id`, then choose one action.

```bash
# Publish now
curl -fsS -X POST "$base/posts/$POST_ID/publish" -H "$auth"

# Or schedule the draft for a future time in UTC
curl -fsS "$base/posts/$POST_ID/schedule" -H "$auth" \
  -H 'Content-Type: application/json' -d '{"scheduled_for":"2030-01-15T08:00:00Z"}'
```

Use **Draft writer** to prepare content without publishing. Editing a live entry directly requires both `draft:write` and `content:publish`. Deleting entries requires `content:delete`. The [API reference](https://pocketpress.312.sh/docs/reference/) lists all required permissions per operation. An invalid, expired or revoked key returns 401. Missing permissions return 403.

### Manage your installation

In **Settings → API keys**, expand **Administration · sensitive**. These permissions are off in every preset. Use a separate, short-lived server key per task. Never include a key in browser code.

* **Accounts.** Use `account:read` and `account:write` for the issuing owner’s profile. Use `users:read` for team and invitation lists, `users:write` to create or deactivate editors, and `invitations:write` to invite editors. Editors can publish independently. Changes to sign-in details and owner roles require a session.
* **Keys.** Use `keys:read` for metadata, `keys:create` to delegate explicit permissions, `keys:revoke` to revoke API or agent keys, and `keys:delete` to permanently remove API keys. Child keys cannot grant access to others, exceed their parent’s permissions or outlive it. Revoking the parent disables its children. Agent keys work under `/api/agent/v1`.
* **SQLite backups.** Separate `backups:create`, `backups:read` and `backups:download`. A downloaded ZIP can contain private content, accounts and secrets. Protect archives like production data.
* **Database.** Use `database:read` for engine and trial status. Only supported trial installations can use `database:claim` to request a transfer code. Completing the transfer invalidates the old password. Update `PP_POSTGRES_URL` before restarting.

```bash
# Inspect the database engine (database:read)
curl -fsS "$base/settings/database" -H "$auth"

# Create a SQLite backup without downloading it (backups:create)
curl -fsS "$base/backups" -H "$auth" -H 'Content-Type: application/json' -d '{}'
```

### Update a published entry

When using the Admin API, first save the post or page. Then call [POST /api/admin/v1/posts/{id}/publish](https://pocketpress.312.sh/docs/reference/#post_api_admin_v1_posts_id_publish). For an already published entry, [save a working draft](https://pocketpress.312.sh/docs/reference/#patch_api_admin_v1_posts_id_working_draft) and pass its latest `ETag` in `If-Match` when you [publish the changes](https://pocketpress.312.sh/docs/reference/#post_api_admin_v1_posts_id_working_draft_publish). On 412, fetch the current version and reconcile the edits.

Owners can enable `require_review_before_publish` in **Settings → General**. With this option enabled, [submit the saved version for review](https://pocketpress.312.sh/docs/reference/#post_api_admin_v1_posts_id_review_submit). A reviewer can [approve and publish](https://pocketpress.312.sh/docs/reference/#post_api_admin_v1_posts_id_review_publish) that version.

## Start from a template

Choose `post` or `page` when you [create a template](https://pocketpress.312.sh/docs/reference/#post_api_admin_v1_templates). Use `from_post` to start from an existing entry. The [create-post action](https://pocketpress.312.sh/docs/reference/#post_api_admin_v1_templates_id_create_post) creates a draft of the template’s kind, including pages.

Owners can define a `field_group` with typed fields and associate a post template with categories. This example sets the default template for one category.

```http
PUT /api/admin/v1/categories/{id}/template HTTP/1.1
Cookie: pp_session=EXAMPLE_SESSION
Content-Type: application/json

{"template_id":"YOUR_POST_TEMPLATE_ID"}
```

Send an empty `template_id` to [clear the assignment](https://pocketpress.312.sh/docs/reference/#put_api_admin_v1_categories_id_template). Match `template_id` in the [field groups](https://pocketpress.312.sh/docs/reference/#get_api_admin_v1_custom_field_groups) to inspect definitions. Read `data.custom_fields` on the published entry for public values.

## Connect email and media

In **Settings → Email**, owners can [configure a provider](https://pocketpress.312.sh/docs/reference/#put_api_admin_v1_integrations_smtp), [send a test](https://pocketpress.312.sh/docs/reference/#post_api_admin_v1_integrations_smtp_test) and [choose recipients for each form](https://pocketpress.312.sh/docs/reference/#put_api_admin_v1_integrations_forms_id). Team notifications and visitor confirmations are independent. For self-hosted Plunk, use your deployment’s API base URL. Keep provider credentials in PocketPress.

Read the active storage driver and upload limit from [GET /api/admin/v1/integrations](https://pocketpress.312.sh/docs/reference/#get_api_admin_v1_integrations). Choose [Pexels](https://pocketpress.312.sh/docs/reference/#post_api_admin_v1_integrations_pexels_import) to import a file or [Unsplash](https://pocketpress.312.sh/docs/reference/#post_api_admin_v1_integrations_unsplash_import) to link a credited photo.

Resolve `cover_image.url` with `new URL(image.url, base)`. For an Unsplash image, preserve the complete CDN URL and query string. Use `image.unsplash.photographer` and `image.unsplash.profile` to credit the photographer and link to Unsplash.

## Access and previews

Public reads work without a key. For browser requests from a different origin, add your frontend origin to the CORS allowlist. For a private blog, create a `content:read` key in **Settings → API keys** and use it in your frontend’s server environment.

```bash
curl -fsS "$POCKETPRESS_URL/api/v1/posts" \
  -H "Authorization: Bearer $POCKETPRESS_API_KEY"
```

To preview a draft, use the short-lived token issued for that post or page. From your server, request `/api/v1/preview/posts/{slug}?token=…` or the corresponding `preview/pages` route. Preview responses use `Cache-Control: no-store`.

A `404` with `error.code` set to `api_disabled` means the public API is off or setup is incomplete. A `401` on a preview can mean the token expired. Generate a fresh preview from the editor.

## Use the TypeScript SDK

From a checkout of [the documented revision](https://github.com/312-Technologies/pocketpress/tree/132faf67d462d50f27894f7d66aa4aff6260abc8), build and pack the SDK. Then install the resulting tarball in your frontend project.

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

Follow the [frontend integration guide](https://pocketpress.312.sh/docs/guides/docs/integration.md) for framework examples.

## Endpoint reference

[Browse all endpoints with request and response examples ↗](https://pocketpress.312.sh/docs/reference/).

Append these paths to `/api/v1` on your instance. Use the [OpenAPI specification ↗](https://pocketpress.312.sh/docs/reference/openapi.yaml) for request schemas and response fields.

GET /locales
:   Read the default language and public language profiles.

POST /analytics/collect
:   Record a view from the configured frontend origin when collection is enabled.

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
