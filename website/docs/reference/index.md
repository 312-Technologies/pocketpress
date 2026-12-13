API v1 · v0.1.0-beta.11+132faf6

# API Reference

Find a route, its access requirements and an example exchange. Replace path parameters and example credentials with values from your instance.

[OpenAPI 3.1](https://pocketpress.312.sh/docs/reference/openapi.yaml) · [Example data](https://pocketpress.312.sh/docs/reference/examples.json) · [API source ↗](https://github.com/312-Technologies/pocketpress/tree/132faf67d462d50f27894f7d66aa4aff6260abc8/api)

## Reading the examples

Content reads return published entries. With the public API switched off, send a server-side `Authorization: Bearer` credential with `content:read`. Admin operations accept a signed-in session or, where listed, a [server-side API key](https://pocketpress.312.sh/docs/#publishing) with every permission shown. Send one credential per request. Agent operations use an agent key with the scope shown for each route.

For a lightweight archive use `?view=summary&page=1&per_page=20`. Post, page and scoped post lists accept both `search` and `q`. On author, category and tag collections, add `page` or `per_page` to opt into pagination.

Most API errors include a machine-readable code. The Analytics collector returns empty 400 and 403 responses. For example, an anonymous request for posts on a private instance returns `404`.

```
{
  "error": {
    "code": "api_disabled",
    "message": "The public API is disabled.",
    "details": null
  }
}
```

## Content and delivery

[GET /api/files/{id}/{filename}](https://pocketpress.312.sh/docs/reference/endpoints/get_api_files_id_filename.md)

[GET /api/v1/atom.xml](https://pocketpress.312.sh/docs/reference/endpoints/get_api_v1_atom_xml.md)

[GET /api/v1/authors](https://pocketpress.312.sh/docs/reference/endpoints/get_api_v1_authors.md)

[GET /api/v1/authors/{slug}](https://pocketpress.312.sh/docs/reference/endpoints/get_api_v1_authors_slug.md)

[GET /api/v1/authors/{slug}/posts](https://pocketpress.312.sh/docs/reference/endpoints/get_api_v1_authors_slug_posts.md)

[GET /api/v1/categories](https://pocketpress.312.sh/docs/reference/endpoints/get_api_v1_categories.md)

[GET /api/v1/categories/{slug}](https://pocketpress.312.sh/docs/reference/endpoints/get_api_v1_categories_slug.md)

[GET /api/v1/categories/{slug}/posts](https://pocketpress.312.sh/docs/reference/endpoints/get_api_v1_categories_slug_posts.md)

[GET /api/v1/feed.atom](https://pocketpress.312.sh/docs/reference/endpoints/get_api_v1_feed_atom.md)

[GET /api/v1/feed.rss](https://pocketpress.312.sh/docs/reference/endpoints/get_api_v1_feed_rss.md)

[GET /api/v1/feed.xml](https://pocketpress.312.sh/docs/reference/endpoints/get_api_v1_feed_xml.md)

[GET /api/v1/forms/{slug}](https://pocketpress.312.sh/docs/reference/endpoints/get_api_v1_forms_slug.md)

[POST /api/v1/forms/{slug}/submissions](https://pocketpress.312.sh/docs/reference/endpoints/post_api_v1_forms_slug_submissions.md)

[GET /api/v1/locales](https://pocketpress.312.sh/docs/reference/endpoints/get_api_v1_locales.md)

[GET /api/v1/pages](https://pocketpress.312.sh/docs/reference/endpoints/get_api_v1_pages.md)

[GET /api/v1/pages/{slug}](https://pocketpress.312.sh/docs/reference/endpoints/get_api_v1_pages_slug.md)

[GET /api/v1/posts](https://pocketpress.312.sh/docs/reference/endpoints/get_api_v1_posts.md)

[GET /api/v1/posts/{slug}](https://pocketpress.312.sh/docs/reference/endpoints/get_api_v1_posts_slug.md)

[GET /api/v1/preview/pages/{slug}](https://pocketpress.312.sh/docs/reference/endpoints/get_api_v1_preview_pages_slug.md)

[GET /api/v1/preview/posts/{slug}](https://pocketpress.312.sh/docs/reference/endpoints/get_api_v1_preview_posts_slug.md)

[GET /api/v1/redirects/pages/{slug}](https://pocketpress.312.sh/docs/reference/endpoints/get_api_v1_redirects_pages_slug.md)

[GET /api/v1/redirects/posts/{slug}](https://pocketpress.312.sh/docs/reference/endpoints/get_api_v1_redirects_posts_slug.md)

[GET /api/v1/sitemap.xml](https://pocketpress.312.sh/docs/reference/endpoints/get_api_v1_sitemap_xml.md)

[GET /api/v1/tags](https://pocketpress.312.sh/docs/reference/endpoints/get_api_v1_tags.md)

[GET /api/v1/tags/{slug}](https://pocketpress.312.sh/docs/reference/endpoints/get_api_v1_tags_slug.md)

[GET /api/v1/tags/{slug}/posts](https://pocketpress.312.sh/docs/reference/endpoints/get_api_v1_tags_slug_posts.md)

[GET /healthz](https://pocketpress.312.sh/docs/reference/endpoints/get_healthz.md)

## Analytics

[GET /api/admin/v1/analytics/overview](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_analytics_overview.md)

[GET /api/admin/v1/analytics/realtime](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_analytics_realtime.md)

[GET /api/admin/v1/analytics/settings](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_analytics_settings.md)

[PUT /api/admin/v1/analytics/settings](https://pocketpress.312.sh/docs/reference/endpoints/put_api_admin_v1_analytics_settings.md)

[POST /api/v1/analytics/collect](https://pocketpress.312.sh/docs/reference/endpoints/post_api_v1_analytics_collect.md)

## Integrations

[GET /api/admin/v1/integrations](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_integrations.md)

[PUT /api/admin/v1/integrations/forms/{id}](https://pocketpress.312.sh/docs/reference/endpoints/put_api_admin_v1_integrations_forms_id.md)

[PUT /api/admin/v1/integrations/pexels](https://pocketpress.312.sh/docs/reference/endpoints/put_api_admin_v1_integrations_pexels.md)

[POST /api/admin/v1/integrations/pexels/import](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_integrations_pexels_import.md)

[GET /api/admin/v1/integrations/pexels/photos](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_integrations_pexels_photos.md)

[PUT /api/admin/v1/integrations/smtp](https://pocketpress.312.sh/docs/reference/endpoints/put_api_admin_v1_integrations_smtp.md)

[POST /api/admin/v1/integrations/smtp/retry](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_integrations_smtp_retry.md)

[POST /api/admin/v1/integrations/smtp/test](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_integrations_smtp_test.md)

[PUT /api/admin/v1/integrations/unsplash](https://pocketpress.312.sh/docs/reference/endpoints/put_api_admin_v1_integrations_unsplash.md)

[POST /api/admin/v1/integrations/unsplash/import](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_integrations_unsplash_import.md)

[GET /api/admin/v1/integrations/unsplash/photos](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_integrations_unsplash_photos.md)

[DELETE /api/admin/v1/integrations/{service}](https://pocketpress.312.sh/docs/reference/endpoints/delete_api_admin_v1_integrations_service.md)

## Administration

[GET /api/admin/v1/agent-keys](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_agent_keys.md)

[POST /api/admin/v1/agent-keys](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_agent_keys.md)

[DELETE /api/admin/v1/agent-keys/{id}](https://pocketpress.312.sh/docs/reference/endpoints/delete_api_admin_v1_agent_keys_id.md)

[GET /api/admin/v1/api-keys](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_api_keys.md)

[POST /api/admin/v1/api-keys](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_api_keys.md)

[DELETE /api/admin/v1/api-keys/{id}](https://pocketpress.312.sh/docs/reference/endpoints/delete_api_admin_v1_api_keys_id.md)

[POST /api/admin/v1/api-keys/{id}/revoke](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_api_keys_id_revoke.md)

[POST /api/admin/v1/auth/login](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_auth_login.md)

[POST /api/admin/v1/auth/logout](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_auth_logout.md)

[GET /api/admin/v1/auth/me](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_auth_me.md)

[PATCH /api/admin/v1/auth/me](https://pocketpress.312.sh/docs/reference/endpoints/patch_api_admin_v1_auth_me.md)

[GET /api/admin/v1/authors](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_authors.md)

[GET /api/admin/v1/backups](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_backups.md)

[POST /api/admin/v1/backups](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_backups.md)

[GET /api/admin/v1/backups/{name}](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_backups_name.md)

[GET /api/admin/v1/calendar](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_calendar.md)

[GET /api/admin/v1/categories](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_categories.md)

[POST /api/admin/v1/categories](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_categories.md)

[DELETE /api/admin/v1/categories/{id}](https://pocketpress.312.sh/docs/reference/endpoints/delete_api_admin_v1_categories_id.md)

[PATCH /api/admin/v1/categories/{id}](https://pocketpress.312.sh/docs/reference/endpoints/patch_api_admin_v1_categories_id.md)

[PUT /api/admin/v1/categories/{id}/template](https://pocketpress.312.sh/docs/reference/endpoints/put_api_admin_v1_categories_id_template.md)

[GET /api/admin/v1/custom-field-groups](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_custom_field_groups.md)

[POST /api/admin/v1/custom-field-groups](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_custom_field_groups.md)

[PUT /api/admin/v1/custom-field-groups/{id}](https://pocketpress.312.sh/docs/reference/endpoints/put_api_admin_v1_custom_field_groups_id.md)

[POST /api/admin/v1/deliveries/{id}/retry](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_deliveries_id_retry.md)

[GET /api/admin/v1/forms](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_forms.md)

[POST /api/admin/v1/forms](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_forms.md)

[GET /api/admin/v1/forms/captcha-providers](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_forms_captcha_providers.md)

[DELETE /api/admin/v1/forms/{id}](https://pocketpress.312.sh/docs/reference/endpoints/delete_api_admin_v1_forms_id.md)

[GET /api/admin/v1/forms/{id}](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_forms_id.md)

[PUT /api/admin/v1/forms/{id}](https://pocketpress.312.sh/docs/reference/endpoints/put_api_admin_v1_forms_id.md)

[POST /api/admin/v1/forms/{id}/publish](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_forms_id_publish.md)

[GET /api/admin/v1/forms/{id}/submissions](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_forms_id_submissions.md)

[DELETE /api/admin/v1/forms/{id}/submissions/{submissionID}](https://pocketpress.312.sh/docs/reference/endpoints/delete_api_admin_v1_forms_id_submissions_submissionID.md)

[POST /api/admin/v1/forms/{id}/unpublish](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_forms_id_unpublish.md)

[GET /api/admin/v1/invitations](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_invitations.md)

[POST /api/admin/v1/invitations](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_invitations.md)

[POST /api/admin/v1/invitations/accept](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_invitations_accept.md)

[POST /api/admin/v1/invitations/lookup](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_invitations_lookup.md)

[DELETE /api/admin/v1/invitations/{id}](https://pocketpress.312.sh/docs/reference/endpoints/delete_api_admin_v1_invitations_id.md)

[POST /api/admin/v1/invitations/{id}/reissue](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_invitations_id_reissue.md)

[GET /api/admin/v1/media](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_media.md)

[POST /api/admin/v1/media](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_media.md)

[GET /api/admin/v1/media-folders](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_media_folders.md)

[POST /api/admin/v1/media-folders](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_media_folders.md)

[DELETE /api/admin/v1/media-folders/{id}](https://pocketpress.312.sh/docs/reference/endpoints/delete_api_admin_v1_media_folders_id.md)

[PATCH /api/admin/v1/media-folders/{id}](https://pocketpress.312.sh/docs/reference/endpoints/patch_api_admin_v1_media_folders_id.md)

[DELETE /api/admin/v1/media/{id}](https://pocketpress.312.sh/docs/reference/endpoints/delete_api_admin_v1_media_id.md)

[PATCH /api/admin/v1/media/{id}](https://pocketpress.312.sh/docs/reference/endpoints/patch_api_admin_v1_media_id.md)

[PUT /api/admin/v1/media/{id}/folder](https://pocketpress.312.sh/docs/reference/endpoints/put_api_admin_v1_media_id_folder.md)

[GET /api/admin/v1/posts](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_posts.md)

[POST /api/admin/v1/posts](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_posts.md)

[POST /api/admin/v1/posts/import/export](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_posts_import_export.md)

[POST /api/admin/v1/posts/import/export/preview](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_posts_import_export_preview.md)

[POST /api/admin/v1/posts/import/ghost](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_posts_import_ghost.md)

[POST /api/admin/v1/posts/import/markdown](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_posts_import_markdown.md)

[POST /api/admin/v1/posts/import/markdown/batch](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_posts_import_markdown_batch.md)

[POST /api/admin/v1/posts/import/markdown/preview](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_posts_import_markdown_preview.md)

[POST /api/admin/v1/posts/import/wordpress](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_posts_import_wordpress.md)

[DELETE /api/admin/v1/posts/{id}](https://pocketpress.312.sh/docs/reference/endpoints/delete_api_admin_v1_posts_id.md)

[GET /api/admin/v1/posts/{id}](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_posts_id.md)

[PATCH /api/admin/v1/posts/{id}](https://pocketpress.312.sh/docs/reference/endpoints/patch_api_admin_v1_posts_id.md)

[GET /api/admin/v1/posts/{id}/agent-activity](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_posts_id_agent_activity.md)

[POST /api/admin/v1/posts/{id}/approve-review](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_posts_id_approve_review.md)

[POST /api/admin/v1/posts/{id}/archive](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_posts_id_archive.md)

[POST /api/admin/v1/posts/{id}/duplicate](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_posts_id_duplicate.md)

[POST /api/admin/v1/posts/{id}/preview-token](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_posts_id_preview_token.md)

[POST /api/admin/v1/posts/{id}/publish](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_posts_id_publish.md)

[POST /api/admin/v1/posts/{id}/request-changes](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_posts_id_request_changes.md)

[GET /api/admin/v1/posts/{id}/review](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_posts_id_review.md)

[POST /api/admin/v1/posts/{id}/review/changes](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_posts_id_review_changes.md)

[POST /api/admin/v1/posts/{id}/review/publish](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_posts_id_review_publish.md)

[POST /api/admin/v1/posts/{id}/review/submit](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_posts_id_review_submit.md)

[GET /api/admin/v1/posts/{id}/revisions](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_posts_id_revisions.md)

[GET /api/admin/v1/posts/{id}/revisions/{revisionId}](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_posts_id_revisions_revisionId.md)

[POST /api/admin/v1/posts/{id}/schedule](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_posts_id_schedule.md)

[POST /api/admin/v1/posts/{id}/submit-review](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_posts_id_submit_review.md)

[POST /api/admin/v1/posts/{id}/unpublish](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_posts_id_unpublish.md)

[POST /api/admin/v1/posts/{id}/withdraw-review](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_posts_id_withdraw_review.md)

[DELETE /api/admin/v1/posts/{id}/working-draft](https://pocketpress.312.sh/docs/reference/endpoints/delete_api_admin_v1_posts_id_working_draft.md)

[GET /api/admin/v1/posts/{id}/working-draft](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_posts_id_working_draft.md)

[PATCH /api/admin/v1/posts/{id}/working-draft](https://pocketpress.312.sh/docs/reference/endpoints/patch_api_admin_v1_posts_id_working_draft.md)

[POST /api/admin/v1/posts/{id}/working-draft/preview-token](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_posts_id_working_draft_preview_token.md)

[POST /api/admin/v1/posts/{id}/working-draft/publish](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_posts_id_working_draft_publish.md)

[POST /api/admin/v1/posts/{id}/working-draft/schedule](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_posts_id_working_draft_schedule.md)

[GET /api/admin/v1/reviews](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_reviews.md)

[GET /api/admin/v1/settings](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_settings.md)

[PATCH /api/admin/v1/settings](https://pocketpress.312.sh/docs/reference/endpoints/patch_api_admin_v1_settings.md)

[PUT /api/admin/v1/settings/branding](https://pocketpress.312.sh/docs/reference/endpoints/put_api_admin_v1_settings_branding.md)

[GET /api/admin/v1/settings/database](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_settings_database.md)

[POST /api/admin/v1/settings/database/trial/claim](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_settings_database_trial_claim.md)

[POST /api/admin/v1/setup](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_setup.md)

[POST /api/admin/v1/setup/database/test](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_setup_database_test.md)

[GET /api/admin/v1/setup/status](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_setup_status.md)

[GET /api/admin/v1/tags](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_tags.md)

[POST /api/admin/v1/tags](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_tags.md)

[DELETE /api/admin/v1/tags/{id}](https://pocketpress.312.sh/docs/reference/endpoints/delete_api_admin_v1_tags_id.md)

[PATCH /api/admin/v1/tags/{id}](https://pocketpress.312.sh/docs/reference/endpoints/patch_api_admin_v1_tags_id.md)

[GET /api/admin/v1/templates](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_templates.md)

[POST /api/admin/v1/templates](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_templates.md)

[DELETE /api/admin/v1/templates/{id}](https://pocketpress.312.sh/docs/reference/endpoints/delete_api_admin_v1_templates_id.md)

[GET /api/admin/v1/templates/{id}](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_templates_id.md)

[PATCH /api/admin/v1/templates/{id}](https://pocketpress.312.sh/docs/reference/endpoints/patch_api_admin_v1_templates_id.md)

[POST /api/admin/v1/templates/{id}/create-post](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_templates_id_create_post.md)

[GET /api/admin/v1/users](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_users.md)

[POST /api/admin/v1/users](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_users.md)

[PATCH /api/admin/v1/users/{id}](https://pocketpress.312.sh/docs/reference/endpoints/patch_api_admin_v1_users_id.md)

[GET /api/admin/v1/webhooks](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_webhooks.md)

[POST /api/admin/v1/webhooks](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_webhooks.md)

[DELETE /api/admin/v1/webhooks/{id}](https://pocketpress.312.sh/docs/reference/endpoints/delete_api_admin_v1_webhooks_id.md)

[PATCH /api/admin/v1/webhooks/{id}](https://pocketpress.312.sh/docs/reference/endpoints/patch_api_admin_v1_webhooks_id.md)

[GET /api/admin/v1/webhooks/{id}/deliveries](https://pocketpress.312.sh/docs/reference/endpoints/get_api_admin_v1_webhooks_id_deliveries.md)

[POST /api/admin/v1/webhooks/{id}/rotate-secret](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_webhooks_id_rotate_secret.md)

[POST /api/admin/v1/webhooks/{id}/test](https://pocketpress.312.sh/docs/reference/endpoints/post_api_admin_v1_webhooks_id_test.md)

## Agent API

[GET /api/agent/v1/capabilities](https://pocketpress.312.sh/docs/reference/endpoints/get_api_agent_v1_capabilities.md)

[GET /api/agent/v1/categories](https://pocketpress.312.sh/docs/reference/endpoints/get_api_agent_v1_categories.md)

[GET /api/agent/v1/content](https://pocketpress.312.sh/docs/reference/endpoints/get_api_agent_v1_content.md)

[POST /api/agent/v1/content](https://pocketpress.312.sh/docs/reference/endpoints/post_api_agent_v1_content.md)

[GET /api/agent/v1/content/{id}](https://pocketpress.312.sh/docs/reference/endpoints/get_api_agent_v1_content_id.md)

[PATCH /api/agent/v1/content/{id}](https://pocketpress.312.sh/docs/reference/endpoints/patch_api_agent_v1_content_id.md)

[POST /api/agent/v1/content/{id}/preview](https://pocketpress.312.sh/docs/reference/endpoints/post_api_agent_v1_content_id_preview.md)

[POST /api/agent/v1/content/{id}/publish](https://pocketpress.312.sh/docs/reference/endpoints/post_api_agent_v1_content_id_publish.md)

[GET /api/agent/v1/content/{id}/review](https://pocketpress.312.sh/docs/reference/endpoints/get_api_agent_v1_content_id_review.md)

[POST /api/agent/v1/content/{id}/review/submit](https://pocketpress.312.sh/docs/reference/endpoints/post_api_agent_v1_content_id_review_submit.md)

[POST /api/agent/v1/content/{id}/schedule](https://pocketpress.312.sh/docs/reference/endpoints/post_api_agent_v1_content_id_schedule.md)

[GET /api/agent/v1/content/{id}/working-draft](https://pocketpress.312.sh/docs/reference/endpoints/get_api_agent_v1_content_id_working_draft.md)

[PATCH /api/agent/v1/content/{id}/working-draft](https://pocketpress.312.sh/docs/reference/endpoints/patch_api_agent_v1_content_id_working_draft.md)

[POST /api/agent/v1/content/{id}/working-draft/preview](https://pocketpress.312.sh/docs/reference/endpoints/post_api_agent_v1_content_id_working_draft_preview.md)

[POST /api/agent/v1/content/{id}/working-draft/publish](https://pocketpress.312.sh/docs/reference/endpoints/post_api_agent_v1_content_id_working_draft_publish.md)

[POST /api/agent/v1/content/{id}/working-draft/schedule](https://pocketpress.312.sh/docs/reference/endpoints/post_api_agent_v1_content_id_working_draft_schedule.md)

[GET /api/agent/v1/custom-field-groups](https://pocketpress.312.sh/docs/reference/endpoints/get_api_agent_v1_custom_field_groups.md)

[GET /api/agent/v1/media](https://pocketpress.312.sh/docs/reference/endpoints/get_api_agent_v1_media.md)

[POST /api/agent/v1/media](https://pocketpress.312.sh/docs/reference/endpoints/post_api_agent_v1_media.md)

[GET /api/agent/v1/tags](https://pocketpress.312.sh/docs/reference/endpoints/get_api_agent_v1_tags.md)
