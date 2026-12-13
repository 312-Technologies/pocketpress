# GET /api/admin/v1/api-keys

GET /api/admin/v1/api-keys

Access: Owner session or API key with keys:read

## Request

```http
GET /api/admin/v1/api-keys
Cookie: pp_session=EXAMPLE_SESSION
```

## Response · 200 application/json

```json
{
  "api_keys": [
    {
      "id": "01a2639a-495c-7e15-8cff-ce884dd95e45",
      "name": "CI reader",
      "prefix": "EXAMPLE_PREFIX",
      "scopes": [
        "content:read",
        "preview:read"
      ],
      "expires_at": null,
      "last_used_at": null,
      "revoked_at": null,
      "created_at": "2026-12-11T05:36:25Z"
    }
  ],
  "permissions": [
    {
      "group": "Posts & pages",
      "scope": "content:read",
      "label": "Read published content",
      "description": "Read private Content API endpoints, feeds and sitemaps.",
      "operations": []
    },
    {
      "group": "Posts & pages",
      "scope": "preview:read",
      "label": "Preview drafts",
      "description": "Read previews without a temporary token.",
      "operations": [
        "POST posts/{id}/preview-token",
        "POST posts/{id}/working-draft/preview-token"
      ]
    },
    {
      "group": "Posts & pages",
      "scope": "draft:read",
      "label": "Read all posts and pages",
      "description": "Include drafts, revisions, reviews, authors and the calendar.",
      "operations": [
        "GET posts",
        "GET posts/{id}",
        "GET authors",
        "GET calendar",
        "GET posts/{id}/revisions",
        "GET posts/{id}/revisions/{revisionId}",
        "GET posts/{id}/agent-activity",
        "GET posts/{id}/working-draft",
        "GET reviews",
        "GET posts/{id}/review",
        "POST posts/{id}/duplicate",
        "POST posts/{id}/preview-token",
        "POST posts/{id}/working-draft/preview-token",
        "POST templates"
      ]
    },
    {
      "group": "Posts & pages",
      "scope": "draft:write",
      "label": "Write drafts",
      "description": "Create, edit, duplicate and submit drafts. Editing live content also requires publishing.",
      "operations": [
        "POST posts",
        "PATCH posts/{id}",
        "PATCH posts/{id}/working-draft",
        "POST posts/{id}/duplicate",
        "POST posts/{id}/submit-review",
        "POST posts/{id}/withdraw-review",
        "POST posts/{id}/review/submit",
        "POST templates/{id}/create-post",
        "POST posts/import/markdown",
        "POST posts/import/wordpress",
        "POST posts/import/ghost",
        "POST posts/import/markdown/batch",
        "POST posts/import/export"
      ]
    },
    {
      "group": "Posts & pages",
      "scope": "content:publish",
      "label": "Publish and schedule",
      "description": "Publish, schedule, unpublish and archive posts, pages and updates.",
      "operations": [
        "POST posts/{id}/publish",
        "POST posts/{id}/schedule",
        "POST posts/{id}/archive",
        "POST posts/{id}/unpublish",
        "POST posts/{id}/working-draft/publish",
        "POST posts/{id}/working-draft/schedule",
        "POST posts/{id}/review/publish",
        "POST posts/import/markdown",
        "POST posts/import/wordpress",
        "POST posts/import/ghost"
      ]
    },
    {
      "group": "Posts & pages",
      "scope": "content:review",
      "label": "Review drafts",
      "description": "Approve or request changes. Publishing a review also requires publishing access.",
      "operations": [
        "POST posts/{id}/approve-review",
        "POST posts/{id}/request-changes",
        "POST posts/{id}/review/changes",
        "POST posts/{id}/review/publish"
      ]
    },
    {
      "group": "Posts & pages",
      "scope": "content:delete",
      "label": "Delete content",
      "description": "Delete posts and pages or discard working drafts.",
      "operations": [
        "DELETE posts/{id}",
        "DELETE posts/{id}/working-draft"
      ]
    },
    {
      "group": "Posts & pages",
      "scope": "content:import",
      "label": "Import content",
      "description": "Preview and import Markdown, Ghost, WordPress and PocketPress files. Imports require draft and taxonomy writes. Single and migration imports also require publishing.",
      "operations": [
        "POST posts/import/markdown",
        "POST posts/import/wordpress",
        "POST posts/import/ghost",
        "POST posts/import/markdown/batch",
        "POST posts/import/export",
        "POST posts/import/markdown/preview",
        "POST posts/import/export/preview"
      ]
    },
    {
      "group": "Organization & media",
      "scope": "taxonomy:read",
      "label": "Read categories and tags",
      "description": "List all categories and tags.",
      "operations": [
        "GET categories",
        "GET tags"
      ]
    },
    {
      "group": "Organization & media",
      "scope": "taxonomy:write",
      "label": "Manage categories and tags",
      "description": "Create, rename and delete categories and tags or assign templates.",
      "operations": [
        "POST categories",
        "PATCH categories/{id}",
        "DELETE categories/{id}",
        "PUT categories/{id}/template",
        "POST tags",
        "PATCH tags/{id}",
        "DELETE tags/{id}",
        "POST posts/import/markdown",
        "POST posts/import/wordpress",
        "POST posts/import/ghost",
        "POST posts/import/markdown/batch",
        "POST posts/import/export"
      ]
    },
    {
      "group": "Organization & media",
      "scope": "templates:read",
      "label": "Read templates and fields",
      "description": "List templates and field definitions or use a template for a draft.",
      "operations": [
        "GET templates",
        "GET templates/{id}",
        "GET custom-field-groups",
        "POST templates/{id}/create-post"
      ]
    },
    {
      "group": "Organization & media",
      "scope": "templates:write",
      "label": "Manage templates and fields",
      "description": "Create templates from content with draft read access. Edit and delete templates and configure custom fields.",
      "operations": [
        "POST templates",
        "PATCH templates/{id}",
        "DELETE templates/{id}",
        "POST custom-field-groups",
        "PUT custom-field-groups/{id}"
      ]
    },
    {
      "group": "Organization & media",
      "scope": "media:read",
      "label": "Read media",
      "description": "Browse files, folders and stock photos.",
      "operations": [
        "GET media",
        "GET media-folders",
        "GET integrations/unsplash/photos",
        "GET integrations/pexels/photos"
      ]
    },
    {
      "group": "Organization & media",
      "scope": "media:write",
      "label": "Manage media",
      "description": "Upload, import, edit and organize media.",
      "operations": [
        "POST media",
        "PATCH media/{id}",
        "POST media-folders",
        "PATCH media-folders/{id}",
        "PUT media/{id}/folder",
        "POST integrations/unsplash/import",
        "POST integrations/pexels/import"
      ]
    },
    {
      "group": "Organization & media",
      "scope": "media:delete",
      "label": "Delete media",
      "description": "Remove media and folders.",
      "operations": [
        "DELETE media/{id}",
        "DELETE media-folders/{id}"
      ]
    },
    {
      "group": "Forms & analytics",
      "scope": "forms:read",
      "label": "Read forms",
      "description": "Read form definitions and CAPTCHA providers.",
      "operations": [
        "GET forms",
        "GET forms/{id}",
        "GET forms/captcha-providers"
      ]
    },
    {
      "group": "Forms & analytics",
      "scope": "forms:write",
      "label": "Manage forms",
      "description": "Create, edit and publish forms. Deleting a form also requires submission deletion access.",
      "operations": [
        "POST forms",
        "PUT forms/{id}",
        "POST forms/{id}/publish",
        "POST forms/{id}/unpublish",
        "DELETE forms/{id}"
      ]
    },
    {
      "group": "Forms & analytics",
      "scope": "submissions:read",
      "label": "Read submissions",
      "description": "Access private form responses.",
      "operations": [
        "GET forms/{id}/submissions"
      ]
    },
    {
      "group": "Forms & analytics",
      "scope": "submissions:delete",
      "label": "Delete submissions",
      "description": "Remove responses or allow deletion of an entire form.",
      "operations": [
        "DELETE forms/{id}/submissions/{submissionID}",
        "DELETE forms/{id}"
      ]
    },
    {
      "group": "Forms & analytics",
      "scope": "analytics:read",
      "label": "Read analytics",
      "description": "Read reports, real-time traffic and tracking settings.",
      "operations": [
        "GET analytics/overview",
        "GET analytics/realtime",
        "GET analytics/settings"
      ]
    },
    {
      "group": "Forms & analytics",
      "scope": "analytics:write",
      "label": "Manage analytics",
      "description": "Change tracking settings.",
      "operations": [
        "PUT analytics/settings"
      ]
    },
    {
      "group": "Site & integrations",
      "scope": "settings:read",
      "label": "Read settings",
      "description": "Read site settings and language configuration.",
      "operations": [
        "GET settings"
      ]
    },
    {
      "group": "Site & integrations",
      "scope": "settings:write",
      "label": "Manage settings",
      "description": "Change site settings, branding, access policies and languages.",
      "operations": [
        "PATCH settings",
        "PUT settings/branding"
      ]
    },
    {
      "group": "Site & integrations",
      "scope": "webhooks:read",
      "label": "Read webhooks",
      "description": "View endpoints and delivery history.",
      "operations": [
        "GET webhooks",
        "GET webhooks/{id}/deliveries"
      ]
    },
    {
      "group": "Site & integrations",
      "scope": "webhooks:write",
      "label": "Manage webhooks",
      "description": "Send events to external services, rotate secrets and retry deliveries.",
      "operations": [
        "POST webhooks",
        "PATCH webhooks/{id}",
        "DELETE webhooks/{id}",
        "POST webhooks/{id}/rotate-secret",
        "POST webhooks/{id}/test",
        "POST deliveries/{id}/retry"
      ]
    },
    {
      "group": "Site & integrations",
      "scope": "integrations:read",
      "label": "Read integrations",
      "description": "Inspect connected services and delivery status.",
      "operations": [
        "GET integrations"
      ]
    },
    {
      "group": "Site & integrations",
      "scope": "integrations:write",
      "label": "Manage integrations",
      "description": "Configure providers, email and form destinations. Test and retry email delivery.",
      "operations": [
        "PUT integrations/smtp",
        "POST integrations/smtp/test",
        "POST integrations/smtp/retry",
        "PUT integrations/forms/{id}",
        "DELETE integrations/{service}",
        "PUT integrations/pexels",
        "PUT integrations/unsplash"
      ]
    },
    {
      "group": "Administration · sensitive",
      "scope": "account:read",
      "label": "Read my account",
      "description": "View the issuing owner’s profile and email.",
      "operations": [
        "GET auth/me"
      ]
    },
    {
      "group": "Administration · sensitive",
      "scope": "account:write",
      "label": "Edit my profile",
      "description": "Update the issuing owner’s public profile. Sign-in details stay protected.",
      "operations": [
        "PATCH auth/me"
      ]
    },
    {
      "group": "Administration · sensitive",
      "scope": "users:read",
      "label": "List team members",
      "description": "Read team accounts, email addresses and pending invitations.",
      "operations": [
        "GET users",
        "GET invitations"
      ]
    },
    {
      "group": "Administration · sensitive",
      "scope": "users:write",
      "label": "Manage editors",
      "description": "Create editor accounts and manage their profiles and access. New editors can publish independently.",
      "operations": [
        "POST users",
        "PATCH users/{id}"
      ]
    },
    {
      "group": "Administration · sensitive",
      "scope": "invitations:write",
      "label": "Manage editor invitations",
      "description": "Invite, reissue or revoke editor invitations. Accepted editors can publish independently.",
      "operations": [
        "POST invitations",
        "POST invitations/{id}/reissue",
        "DELETE invitations/{id}"
      ]
    },
    {
      "group": "Administration · sensitive",
      "scope": "keys:read",
      "label": "List credentials",
      "description": "View API and agent key metadata, never raw secrets.",
      "operations": [
        "GET api-keys",
        "GET agent-keys"
      ]
    },
    {
      "group": "Administration · sensitive",
      "scope": "keys:create",
      "label": "Issue credentials",
      "description": "Create API and agent keys within this key’s permissions and lifetime. Child keys cannot issue more keys.",
      "operations": [
        "POST api-keys",
        "POST agent-keys"
      ]
    },
    {
      "group": "Administration · sensitive",
      "scope": "keys:revoke",
      "label": "Revoke credentials",
      "description": "Revoke API and agent keys, including their delegated keys.",
      "operations": [
        "POST api-keys/{id}/revoke",
        "DELETE agent-keys/{id}"
      ]
    },
    {
      "group": "Administration · sensitive",
      "scope": "keys:delete",
      "label": "Delete API keys",
      "description": "Permanently remove API keys and their children.",
      "operations": [
        "DELETE api-keys/{id}"
      ]
    },
    {
      "group": "Administration · sensitive",
      "scope": "backups:read",
      "label": "List backups",
      "description": "View backup filenames, dates and sizes.",
      "operations": [
        "GET backups"
      ]
    },
    {
      "group": "Administration · sensitive",
      "scope": "backups:create",
      "label": "Create backups",
      "description": "Create a full ZIP archive on SQLite installations.",
      "operations": [
        "POST backups"
      ]
    },
    {
      "group": "Administration · sensitive",
      "scope": "backups:download",
      "label": "Download backups",
      "description": "Download private site data, including account records and stored secrets.",
      "operations": [
        "GET backups/{name}"
      ]
    },
    {
      "group": "Administration · sensitive",
      "scope": "database:read",
      "label": "Read database status",
      "description": "Read the current database engine and trial status.",
      "operations": [
        "GET settings/database"
      ]
    },
    {
      "group": "Administration · sensitive",
      "scope": "database:claim",
      "label": "Claim a trial database",
      "description": "Request a transfer code on supported trial installations. Completing transfer revokes the old database password.",
      "operations": [
        "POST settings/database/trial/claim"
      ]
    }
  ]
}
```

Documented response codes: 200, 401, 403

[Request and response schemas](https://pocketpress.312.sh/docs/reference/openapi.yaml)
