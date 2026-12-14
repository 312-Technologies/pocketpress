# Writing and importing Markdown

## Writing in a post or page

Choose **Markdown** in the editor or type `/markdown` in an empty paragraph.
Write a full article or a short section and check the live preview. Choose
**Insert block** to add it to the document, then save the draft as usual.
**Edit Markdown** reopens the original source. Cancel discards unapplied changes.

Use `/callout`, `/mermaid`, `/math`, `/table` or `/tasks` for a starter block.
The Callout menu can also wrap selected lines. Each block accepts up to 1 MiB
of source, subject to the overall document limits. When you paste multiline
plain text with extended Markdown into an empty paragraph, the editor recognizes
it automatically. Use the Markdown dialog for rich clipboard content.

The editor supports GitHub Flavored Markdown tables, task lists, strikethrough,
automatic links and fenced code. Tasks render as read-only symbols. Change
`[ ]` to `[x]` in the source to complete one. GitHub-style alerts accept
`[!NOTE]`, `[!TIP]`, `[!IMPORTANT]`, `[!WARNING]` and `[!CAUTION]`.

````markdown
> [!TIP]
> Check **both** the graph and its labels.

| Step | Owner |
| --- | --- |
| Review | Editor |

- [x] Write the draft
- [ ] Review the diagram

```mermaid
flowchart LR
  A[Draft] --> B[Review] --> C[Publish]
```

The average of $n$ observations is

$$
\bar{x} = \frac{1}{n}\sum_{i=1}^{n} x_i
$$
````

Use `$…$` for inline KaTeX, `$$…$$` on separate lines for display math, or
a fenced `math` or `katex` block. Escape a literal dollar sign with `\$`.
Keep spaces outside inline delimiters. For a literal example, use backticks.
Raw HTML is shown as text and MDX is not executed.

## Rendering on your website

Render the sanitized `content_html` field. The API returns ordinary HTML for
tables and alerts, with code elements holding TeX and Mermaid source. Add the
stylesheet and script once to your site layout, replacing the example origin
with your PocketPress URL.

```html
<link rel="stylesheet" href="https://cms.example.com/pocketpress-markdown.css">
<script defer src="https://cms.example.com/pocketpress-markdown.js"></script>
```

The script loads KaTeX and Mermaid from the same PocketPress instance only
when needed. For client-side navigation, call
`await window.PocketPressMarkdown.render(articleElement)` after inserting
the article. Add `data-manual` to the script to skip the initial page scan.
If you host these assets yourself, copy both files and the adjacent `pp-render/`
directory. Your content security policy must allow the asset origin for
scripts, styles and fonts, and `data:` images for rendered diagrams.

The source stays readable without JavaScript and when rendering fails.
Mermaid configuration directives and click actions are disabled. The renderer
limits diagrams to 50,000 characters and equations to 10,000 characters.
KaTeX runs with trust disabled. No external diagram service is used.

## Drop a Markdown file

Drag one UTF-8 `.md` or `.markdown` file (up to 1 MiB) onto **Posts** or
**Pages** to open a new post or page. You can also drop it directly into
an open editor. PocketPress validates the file using the import preview API.
Choose **Save draft** when you are ready. Dropping a file never publishes it.

- In a blank new entry, PocketPress fills the title from YAML, the first
  top-level heading or the filename. It also fills an empty excerpt and
  suggests a slug. Posts can use Featured and existing categories and tags.
- If the editor already contains blocks, the file is appended. The entry
  keeps its title and settings. Use **Undo** to remove the added blocks.
- If a local draft exists, restore or discard it before the file is inserted.
  Restoring puts the imported content after the recovered text.

To create missing categories and tags, use the reviewed post import below.

## Importing a file

Open **Posts → Import Markdown**, choose a UTF-8 `.md` or `.markdown` file
(up to 1 MiB), and review the result. Nothing is saved during preview.

The review shows the title, slug, excerpt, content, existing taxonomy and any
categories/tags that will be created. You can change the title or slug; click
**Refresh preview** to validate those changes. **Create draft** saves the new
post and opens it in the regular writing editor.

## Frontmatter

```markdown
---
title: A new chapter
slug: a-new-chapter
excerpt: The latest news from our team.
featured: true
categories: [News]
tags:
  - Release
  - Product
---

# Hello, world

A paragraph with **bold text**, *emphasis* and [a link](https://example.com).
```

Supported fields are `title`, `slug`, `excerpt`, `featured`, `categories` and `tags`.
Set `featured` to an unquoted YAML boolean (`true` or `false`). It defaults to
`false`. The **Featured** checkbox in the import review overrides the file
value. You can change it later in the post’s **Publish** panel. Marking a
post as featured leaves its publication status unchanged.

Categories/tags accept a YAML string list or a comma-separated string. Existing
terms are reused by normalized slug; missing terms are created only when the
draft is confirmed. Repeated terms are deduplicated.

Without a title, the first top-level `# Heading` outside code fences is used,
then the filename. Without a slug, PocketPress generates one from the title.
Other frontmatter fields are reported as ignored. In particular, `status`,
`author`, dates, cover-image fields and SEO fields do not change the imported
post's publication state, owner or metadata. Add those in the normal editor.

Frontmatter is limited to 64 KiB, with bounded nesting and at most 50 entries
per taxonomy list. Duplicate YAML keys, invalid field types, anchors and aliases
are rejected. Invalid files and conflicts are shown before any data is saved.

## Content support

Dropping a file or using **Import Markdown** creates editable headings,
paragraphs, lists, quotes, images, dividers and code blocks. Links and
strikethrough stay editable in the text. Task lists use ☑ and ☐ markers.

Tables, alerts, Mermaid diagrams and formulas keep their source in separate
Markdown blocks. A paragraph containing inline math keeps its source too.
You can edit surrounding text directly. YAML metadata stays separate.

Image URLs are references, not uploaded assets. PocketPress does not download
remote images or read local filesystem paths. Upload local images in Media and
replace their references in the editor. Unsafe link/image URL schemes are
removed during conversion; generated HTML is also sanitized by the server.

## Converting earlier imports

Owners can open **Posts → Import Markdown → Convert existing Markdown to editor blocks**.
Back up the site, then choose **Scan entries**. Review the matching posts and pages
across all languages before choosing **Convert**. Scanning is read-only. Conversion
updates the editor JSON in place and leaves the published HTML and schedule intact.
Existing working drafts and entries edited since the scan are skipped. A second
scan ignores already converted blocks.

## Saving and conflicts

**Create draft** in the import review creates a **new draft**, attributed to the signed-in owner or
editor. It never publishes, schedules, replaces or merges an existing post.
If a slug already exists, choose another one. Confirmation rechecks the slug
and all validation, so a collision introduced after preview is also rejected.

The new post, missing taxonomy, taxonomy associations and first revision are
saved in a single transaction. A failure rolls everything back. No publication
webhook fires until the post is explicitly published later.

## Admin API

The single-file routes require an owner or editor session cookie.

| Method and route | Behavior |
|---|---|
| `POST /api/admin/v1/posts/import/markdown/preview` | Read-only metadata, taxonomy plan and sanitized content preview |
| `POST /api/admin/v1/posts/import/markdown` | Revalidate and create a new draft; returns `201 {"post": ...}` |

The JSON request contains:

- `filename`: source filename, ending in `.md` or `.markdown`.
- `markdown`: original source, including any YAML frontmatter.
- `content_json`: serialized Lexical document generated by the admin converter.
- `content_html`: its HTML export, sanitized server-side.
- Optional `title`, `slug` and boolean `featured` values override the frontmatter.
  The preview returns the effective value in `preview.featured`.

The browser converts the body to editor JSON and HTML.
The server parses frontmatter, applies metadata overrides, validates permissions,
limits and slug uniqueness, and sanitizes the HTML. As with ordinary post writes,
the server accepts the editor JSON and HTML representations from the client.

Preview returns `200 {"preview": ...}`. The preview includes an `errors` map;
non-empty errors prevent saving but allow the user to correct a title/slug.
Malformed files return `400 validation_failed`. Confirmation also returns
`400 validation_failed` for conflicts or invalid editor data. Missing sessions
return `401`. JSON request bodies use the existing 5 MiB post-write limit;
editor JSON and HTML each retain their existing 2 MiB limits.

No schema migration or additional service is required. YAML parsing reuses the
existing Go YAML dependency, now declared directly.

## Verification

```sh
go test -race ./...
npm test --prefix admin
npm run check --prefix admin
make build
make test-e2e
```

The Playwright suite covers file selection, a read-only preview, correcting the
slug, confirmation, editing the resulting post and keeping it private. Service
tests also inject a revision-write failure to verify transaction rollback.
