<p align="center">
  <img src="admin/src/lib/assets/pocketpress-rounded.svg" alt="PocketPress logo" width="80" height="80">
</p>

<h1 align="center">PocketPress</h1>

<p align="center"><strong>Open-source, self-hosted blog infrastructure</strong></p>

<p align="center">
  Write, review, and publish product blogs, release notes, and pages in one editorial workflow.<br>
  Self-host PocketPress and connect it to Next.js, Astro, SvelteKit, or any frontend that speaks HTTP.
</p>

<p align="center">
  <a href="#install-pocketpress">Install</a> ·
  <a href="https://github.com/312-Technologies/pocketpress/releases">Releases</a> ·
  <a href="#explore-the-workspace">Screenshots</a> ·
  <a href="#documentation">Documentation</a> ·
  <a href="LICENSE">MIT License</a>
</p>

![PocketPress dashboard showing recently edited posts, drafts, and publishing status](docs/screenshots/pocketpress-dashboard.png)

PocketPress draws inspiration from [PocketBase](https://pocketbase.io/) for its simple, self-hosted setup and from [WordPress](https://wordpress.org/) for its familiar writing and publishing workflow.

## From first draft to live on your site

- **Give your team a place to write.** Create posts and pages in a rich-text editor, share draft previews, and schedule updates. Use revision history and editorial review as your team grows.
- **Bring an existing blog.** Import Markdown, Ghost, or WordPress content. Set canonical URLs, search metadata, and social images. Publish RSS and Atom feeds alongside your sitemap.
- **Keep control of your frontend.** Fetch posts and pages through the REST API or TypeScript SDK. Use webhooks to trigger site builds and custom fields to model content for your site.
- **Connect your tools.** Build forms for your website. AI agents can prepare drafts through the Agent API or MCP and submit them for editorial review. Publishing and scheduling require explicit permission.

![PocketPress editor with an article draft and publishing controls](docs/screenshots/pocketpress-editor.png)

## Install PocketPress

The current public release is **v0.1.0-beta.10**. On a fresh Debian or Ubuntu server, point your domain at the server and open ports 80 and 443. Replace `cms.example.com` with your domain and run the installer.

```sh
curl -fsSLo pocketpress-install.sh https://github.com/312-Technologies/pocketpress/releases/download/v0.1.0-beta.10/install.sh && sudo sh pocketpress-install.sh cms.example.com
```

Open the HTTPS setup link and enter the setup code printed by the installer. SQLite and local uploads are ready to use. The setup wizard also supports PostgreSQL, MySQL, and configured S3-compatible storage.

[Public beta release](https://github.com/312-Technologies/pocketpress/releases/tag/v0.1.0-beta.10) · [Docker and production setup](https://github.com/312-Technologies/pocketpress/blob/v0.1.0-beta.10/README.md#quick-start)

For a new deployment on any host, [generate installation tokens](https://pocketpress.312.sh/install/) in your browser and copy the values into your environment settings. Keep the same secrets on redeploy.

### Try the beta locally with Docker

```sh
git clone --branch v0.1.0-beta.10 --depth 1 https://github.com/312-Technologies/pocketpress.git
cd pocketpress
PP_ENV=development docker compose up --build
```

Open http://127.0.0.1:8090 to set up a local blog. The tagged Compose file stores SQLite and uploads in a named volume.

### Read published posts from your frontend

With the public content API enabled, request `GET /api/v1/posts` or pass `?search=release` to search published posts. To use the TypeScript SDK, build it in the same release checkout:

```sh
npm ci --prefix sdk
npm run build --prefix sdk
npm pack ./sdk --pack-destination ./sdk
```

Install the resulting `pocketpress-sdk-0.2.0.tgz` in your frontend project. Point the client at your PocketPress instance:

```ts
import { createPocketPressClient } from "@pocketpress/sdk";

const blog = createPocketPressClient({ baseUrl: "https://press.example.com" });
const { data: posts } = await blog.posts.list({ page: 1 });
```

## Explore the workspace

| Publishing calendar | Media library |
| --- | --- |
| [![Calendar with scheduled posts](docs/screenshots/pocketpress-calendar.png)](docs/screenshots/pocketpress-calendar.png) | [![Media library with folders and image thumbnails](docs/screenshots/pocketpress-media.png)](docs/screenshots/pocketpress-media.png) |
| **Form builder** | **AI agent settings** |
| [![Form builder with a two-step feedback form](docs/screenshots/pocketpress-forms.png)](docs/screenshots/pocketpress-forms.png) | [![Agent credentials and their assigned permissions](docs/screenshots/pocketpress-agents.png)](docs/screenshots/pocketpress-agents.png) |

## Documentation

- [Install PocketPress on Dokploy with Docker Compose](docs/dokploy.md)
- [Frontend integration for Next.js, Astro, and SvelteKit](https://github.com/312-Technologies/pocketpress/blob/v0.1.0-beta.10/docs/integration.md)
- [Content API reference](https://github.com/312-Technologies/pocketpress/blob/v0.1.0-beta.10/api/openapi.yaml) and [JavaScript/TypeScript SDK](https://github.com/312-Technologies/pocketpress/tree/v0.1.0-beta.10/sdk)
- [Agent API and MCP](https://github.com/312-Technologies/pocketpress/blob/v0.1.0-beta.10/docs/agent-api.md)

PocketPress is maintained by [312 Technologies](https://github.com/312-Technologies) and released under the [MIT License](LICENSE). Bug reports and feature ideas are welcome in [GitHub Issues](https://github.com/312-Technologies/pocketpress/issues).

## Operating the public beta

- [Configuration and CLI commands](https://github.com/312-Technologies/pocketpress/blob/v0.1.0-beta.10/README.md#configuration)
- [SQLite backups and restore](https://github.com/312-Technologies/pocketpress/blob/v0.1.0-beta.10/README.md#backups)
- [Import Markdown as drafts](https://github.com/312-Technologies/pocketpress/blob/v0.1.0-beta.10/docs/markdown-import.md)
- [Import Ghost or WordPress posts as drafts](https://github.com/312-Technologies/pocketpress/blob/v0.1.0-beta.10/docs/blog-export-import.md)
- [Feeds and sitemap URLs](https://github.com/312-Technologies/pocketpress/blob/v0.1.0-beta.10/docs/integration.md#feeds-and-sitemap)
- [Image variants](https://github.com/312-Technologies/pocketpress/blob/v0.1.0-beta.10/docs/integration.md#image-variants)
- [Webhook delivery and signature verification](https://github.com/312-Technologies/pocketpress/blob/v0.1.0-beta.10/docs/integration.md#webhook-triggered-rebuilds)

## Developing on main

**Requirements:**

- Go 1.26 or later
- Node.js 22 or later (for the admin SPA build)

Install the admin dependencies with `npm ci --prefix admin` before starting the development servers or running tests.

**Commands:**

```bash
make dev       # Run backend and admin dev servers together
make test      # Run Go, admin, and SDK tests
make lint      # Check gofmt, go vet, admin lint, and SDK type-check
make build     # Build the admin SPA and compile the binary
make clean     # Remove build artifacts
```

**End-to-end tests:**

```bash
cd e2e
npm ci
npx playwright install chromium
npm test
```
