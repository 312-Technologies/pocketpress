Add a blog to my existing website using PocketPress. I want to write in PocketPress and have published posts appear on my site.

1. Get to know my site. Check which framework, routes, styles and components it already uses. Reuse them. If you cannot find my PocketPress URL, ask me for it. It is the address where I open PocketPress, for example https://press.example.com.

2. Connect to my blog. Read https://pocketpress.312.sh/docs/index.md first. For exact routes, inputs and responses, follow https://pocketpress.312.sh/llms.txt. Store the instance address as POCKETPRESS_URL. Try a read-only request to /api/v1/posts?per_page=1. If access is disabled, explain how to enable public reads or use a server-side content:read key. Tell me where to save a key locally if needed. Keep keys out of chat, browser code and Git.

3. Build the blog index. Follow the site’s routing conventions and use /blog unless it already has a blog route. Fetch /api/v1/posts?view=summary&page=1&per_page=10. Read posts from data and use meta.page and meta.total_pages for Previous and Next. Show each title, excerpt, publication date and cover image when available. Link each title to its article and add Blog to the existing navigation.

4. Build the article page. Fetch /api/v1/posts/{slug}?include=blocks using the actual URL-encoded slug. Show the title, author, date and body. Render the ordered blocks using the site’s typography and components. Walk children for inline text and nested lists. For older PocketPress versions or content your renderer cannot represent, use the sanitized content_html for the whole article. Use seo.title and seo.description for page metadata, falling back to the post title and excerpt. The complete plain-text body is in content_text. If you see a form-embed block, fetch /api/v1/forms/{slug} with its slug and render the returned fields and steps in order.

5. Handle everyday cases. An empty blog should say “No posts yet.” A missing article should use the site's 404 page. If PocketPress is temporarily unreachable, show a retry option. Keep the layouts readable on phones. Use real published posts and leave my content and drafts untouched.

6. Check the result. Run the project’s build and relevant tests. Try opening the index, an article and a missing slug. Check pagination if there is a second page. Tell me which files changed, where to set the URL, and which local page to open. If I have no published posts yet, tell me how to publish the first one so I can verify the article layout.
