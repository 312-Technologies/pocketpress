# PocketPress Analytics

Analytics is off by default. It counts visits on your public site, including static and cached pages. Reading the Content API does not generate a view.

## Connect a site

1. As the site owner, open **Analytics → Settings**. Enter the exact public origin, for example `https://example.com`. The scheme, hostname and non-default port must match. Select **Enable Analytics**.
2. Copy the script from Settings into the shared `<head>` of public pages. Replace the example host with your PocketPress host. If you have a Content Security Policy, allow that host in both `script-src` and `connect-src`.
3. Deploy the frontend and open a public page. The first view should appear in **Overview** within a few seconds. A script blocker, Global Privacy Control or Do Not Track can prevent this.

```html
<script defer crossorigin="anonymous" src="https://press.example.com/analytics.js"></script>
```

The script sends an initial view when the page becomes visible and tracks path changes through the History API. Query strings, hashes and trailing slashes alone do not trigger another view. It records only the referring hostname on entry. Direct visits and subsequent internal views appear as Direct.

## Connect posts and pages

Set public post and page URL templates under **Settings → API & Preview**, for example `https://example.com/blog/{slug}`. PocketPress matches the path against published content. On a custom route, place the published content ID from the API on the current article and update it on each client-side navigation.

```html
<article data-pp-content-id="YOUR_CONTENT_ID">…</article>
```

Unmatched paths still appear in Pages. Click a row to filter the chart, breakdowns and online count together. Combine filters, or choose **Clear filters** to start over.

## Reading the numbers

- Visitors are daily estimates. The same reader can count again on a different UTC day. Shared connections and similar browsers can cause undercounts.
- Online counts visitors who viewed a page within the last five minutes. It refreshes every 15 seconds while the dashboard is visible.
- A session ends at midnight UTC or after 30 minutes without a view. Bounce rate is the percentage of sessions with one view. Filtering to one article still considers other pages in each matching session.
- The chart shows 24 hourly buckets or 7 or 30 daily buckets, including the current partial bucket. Comparisons use the same elapsed portion of the preceding period. Breakdowns include up to 100 rows per dimension, ranked by view count.

## Data and deployment

The browser sends a random event ID, a path, a referrer hostname and optionally a content ID. No analytics cookies or persistent browser identifiers are used. The server derives a daily, site-specific identifier from the client IP and browser user agent using a keyed hash. Analytics stores that pseudonym and coarse device, browser and OS categories. It does not store raw IP addresses or raw user agents in the analytics tables. Review reverse proxy logs and backups separately.

Keep private information out of public paths. Omit the script from private pages or mark them with `data-pp-ignore` before the page is measured. The tracker skips common preview and authentication paths. Apply your site's consent preferences before loading the script.

Behind a reverse proxy, set `PP_TRUSTED_PROXIES` to the actual trusted proxy addresses or CIDRs. Country defaults to Unknown. Only turn on the Cloudflare setting when a trusted proxy supplies `CF-IPCountry` and strips or replaces client-supplied values. No external geolocation lookup is made.

The owner can change collection settings and delegate this with an `analytics:write` key. Signed-in team members and keys with `analytics:read` can view reports. **Disable** rejects new events and keeps history for the selected origin. An hourly cleanup removes events older than 60 days. Remove the script as well to stop browser requests. Browser origin checks, duplicate suppression, bot filtering and rate limits reduce noise. Treat reports as estimates, since a public collector cannot prove a visit came from a person.

## HTTP API

Use the [API reference](https://pocketpress.312.sh/docs/reference/#analytics) for complete requests and responses. The tracker loads from `GET /analytics.js`. It only needs the public origin configured for this site. Never embed an admin cookie or API key in the reader’s frontend.

| Method | Path | Access and purpose |
| --- | --- | --- |
| POST | `/api/v1/analytics/collect` | Accept a page view from the configured origin. |
| GET | `/api/admin/v1/analytics/settings` | A signed-in team member can check the origin, collection status, proxy configuration and last recorded view. |
| PUT | `/api/admin/v1/analytics/settings` | The owner can replace the settings. Send all three fields, including the origin when pausing collection. |
| GET | `/api/admin/v1/analytics/overview` | A signed-in team member can read totals, comparison data, the chart and breakdowns. |
| GET | `/api/admin/v1/analytics/realtime` | A signed-in team member can read the number of active visitors in the last five minutes. |

The browser sends a JSON string as `text/plain` with a maximum size of 2,048 bytes. Use a fresh 32-character lowercase hexadecimal `id` for each view. Reuse an ID only when retrying the same event. Send a public `path`, an optional `referrer` hostname and an optional `content_id`. The collector returns an empty 204 for accepted, duplicate and filtered events. A curl user agent triggers the bot filter, so test collection in a browser. An empty 400 indicates an invalid event, 403 indicates disabled tracking or a mismatched origin, and 429 asks the client to wait for the interval in `Retry-After`.

For example, the dashboard requests `/api/admin/v1/analytics/overview?range=7d`. Choose `24h`, `7d` or `30d`. The response contains `current`, `previous`, `points`, `panels` and `online`. Both reports accept the exact panel keys as filters. Combine `path`, `referrer`, `country`, `device`, `browser`, `os`, `content`, `kind` and `language`. Use the entry ID for `content`. URL-encode values such as paths. Timestamps are Unix milliseconds. A `last_view` of zero means that the selected origin has no recorded views.
