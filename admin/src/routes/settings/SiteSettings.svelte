<script lang="ts">
	import { matchingLanguages, publishingLanguages } from '$lib/publishing-languages';
	import { languageName } from '$lib/language-name';
	import SettingsSection from '$lib/components/settings/SettingsSection.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import SettingsRow from '$lib/components/settings/SettingsRow.svelte';
	import { Textarea } from '$lib/components/ui/textarea/index.js';
	import { auth } from '$lib/auth.svelte';
	import { ApiError, getSettings, updateSettings, type Settings, type SettingsPayload } from '$lib/api';
	import { buildTimezoneOptions } from '$lib/timezones';
	import AdminBrandingSettings from './general/AdminBrandingSettings.svelte';
	import Checkbox from '$lib/components/ui/checkbox/checkbox.svelte';
	import Select from '$lib/components/ui/select/select.svelte';

	let { section }: { section: 'general' | 'api' } = $props();
	const isAPI = $derived(section === 'api');
	const title = $derived(isAPI ? 'API & Preview' : 'General settings');

	type LoadState = 'pending' | 'success' | 'error';

	const isOwner = $derived(auth.user?.role === 'owner');
	const timezoneOptions = buildTimezoneOptions().map((zone) => ({ value: zone, label: zone }));
	const settingsFormId = $props.id();

	let loadState = $state<LoadState>('pending');
	let loadError = $state('');

	/** The last-loaded/saved server snapshot — the diff base for PATCH and the dirty check. */
	let baseline = $state<Settings | null>(null);

	let siteName = $state('');
	let siteUrl = $state('');
	let adminTitle = $state('');
	let locale = $state('');
	let availableLocales = $state<string[]>([]);
	let multilingual = $state(false);
	let languageSearch = $state('');
	let pickerOpen = $state(false);
	const profiles = $derived(baseline?.locale_profiles ?? {});
	const languageCodes = $derived([...new Set([locale, ...availableLocales].map(tag => tag.trim().toLowerCase()).filter(Boolean))]);
	const defaultLanguageCodes = $derived(multilingual ? languageCodes : [...new Set([...languageCodes, ...publishingLanguages.map(item => item.code)])]);
	const languageOptions = $derived(pickerOpen ? matchingLanguages(languageSearch).filter(item => !languageCodes.includes(item.code)) : []);
	let requireReview = $state(false);
	let timezone = $state('');
	let previewUrlTemplate = $state('');
	let postUrlTemplate = $state('');
	let pageUrlTemplate = $state('');
	let corsOriginsText = $state('');
	let publicApiEnabled = $state(false);

	let saving = $state(false);
	let saveError = $state('');
	let fieldErrors = $state<Record<string, string>>({});
	let savedAt = $state<Date | null>(null);

	function applySettings(settings: Settings) {
		baseline = settings;
		multilingual = settings.multilingual_enabled ?? false;
		siteName = settings.site_name;
		siteUrl = settings.site_url;
		adminTitle = settings.admin_title;
		locale = settings.locale;
		availableLocales = [...new Set([settings.locale, ...(settings.available_locales ?? [])])];
		requireReview = settings.require_review_before_publish ?? false;
		auth.reviewEnabled = requireReview;
		timezone = settings.timezone;
		previewUrlTemplate = settings.preview_url_template ?? '';
		postUrlTemplate = settings.post_url_template ?? '';
		pageUrlTemplate = settings.page_url_template ?? '';
		corsOriginsText = settings.cors_origins.join('\n');
		publicApiEnabled = settings.public_api_enabled;
	}

	async function loadSettings() {
		loadState = 'pending';
		try {
			const { settings } = await getSettings();
			applySettings(settings);
			loadState = 'success';
		} catch (err) {
			loadError = err instanceof Error ? err.message : 'Unable to load settings.';
			loadState = 'error';
		}
	}

	$effect(() => {
		if (isOwner) loadSettings();
	});

	function parseCorsOrigins(text: string): string[] {
		return text
			.split('\n')
			.map((line) => line.trim())
			.filter((line) => line.length > 0);
	}

	function sameOrigins(a: string[], b: string[]): boolean {
		return a.length === b.length && a.every((value, i) => value === b[i]);
	}

	/** Diffs the live form against `baseline`, returning only the fields that changed — PATCH is partial, so untouched fields (including default_author/webhook_user_agent, which aren't even in this form) are never sent. */
	function buildChangedPayload(): SettingsPayload {
		if (!baseline) return {};
		const payload: SettingsPayload = {};
		if (!isAPI) {
			if (siteName !== baseline.site_name) payload.site_name = siteName;
			if (siteUrl !== baseline.site_url) payload.site_url = siteUrl;
			if (adminTitle !== baseline.admin_title) payload.admin_title = adminTitle;
			if (locale !== baseline.locale) payload.locale = locale;
			if (multilingual !== !!baseline.multilingual_enabled) payload.multilingual_enabled = multilingual;
			const parsedLocales = languageCodes;
			if (!sameOrigins(parsedLocales, baseline.available_locales ?? [baseline.locale])) payload.available_locales = parsedLocales;
			if (requireReview !== (baseline.require_review_before_publish ?? false)) payload.require_review_before_publish = requireReview;
			if (timezone !== baseline.timezone) payload.timezone = timezone;
			return payload;
		}

		const normalizedTemplate = previewUrlTemplate.trim() === '' ? null : previewUrlTemplate;
		if (normalizedTemplate !== baseline.preview_url_template) {
			payload.preview_url_template = normalizedTemplate;
		}
		const normalizedPostTemplate = postUrlTemplate.trim() === '' ? null : postUrlTemplate;
		if (normalizedPostTemplate !== (baseline.post_url_template ?? null)) {
			payload.post_url_template = normalizedPostTemplate;
		}

		const normalizedPageTemplate = pageUrlTemplate.trim() || null;
		if (normalizedPageTemplate !== (baseline.page_url_template ?? null)) {
			payload.page_url_template = normalizedPageTemplate;
		}

		const origins = parseCorsOrigins(corsOriginsText);
		if (!sameOrigins(origins, baseline.cors_origins)) payload.cors_origins = origins;

		if (publicApiEnabled !== baseline.public_api_enabled) {
			payload.public_api_enabled = publicApiEnabled;
		}

		return payload;
	}

	const hasUnsavedChanges = $derived(Object.keys(buildChangedPayload()).length > 0);

	function formatSavedAt(date: Date): string {
		const hh = String(date.getHours()).padStart(2, '0');
		const mm = String(date.getMinutes()).padStart(2, '0');
		return `Saved ${hh}:${mm}`;
	}

	async function handleSubmit(event: SubmitEvent) {
		event.preventDefault();
		if (saving) return;
		saveError = '';
		fieldErrors = {};

		const payload = buildChangedPayload();
		if (Object.keys(payload).length === 0) {
			savedAt = new Date();
			return;
		}

		saving = true;
		try {
			const { settings } = await updateSettings(payload);
			applySettings(settings);
			auth.branding = { ...auth.branding, title: settings.admin_title };
			savedAt = new Date();
		} catch (err) {
			if (err instanceof ApiError && err.code === 'validation_failed') {
				fieldErrors = err.details ?? {};
				saveError = err.message;
			} else if (err instanceof ApiError) {
				saveError = err.message;
			} else {
				saveError = 'Unable to save settings.';
			}
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head><title>{title} · {auth.adminTitle}</title></svelte:head>

<div class="mx-auto w-full max-w-[54rem]">
	<header class="mb-7 flex flex-wrap items-center justify-between gap-x-4 gap-y-2 border-b border-border pb-4 compact:mb-5 compact:pb-3">
		<h1 class="pp-page-title">{title}</h1>
		{#if isOwner && loadState === 'success'}
			<div class="flex items-center gap-3">
				{#if savedAt}<span role="status" class="text-xs text-muted-foreground">{formatSavedAt(savedAt)}</span>{/if}
				<Button form={settingsFormId} size="sm" type="submit" variant="primary" disabled={saving}>{saving ? 'Saving…' : 'Save'}</Button>
			</div>
		{/if}
		{#if saveError}<p class="w-full text-xs text-destructive" role="alert">{saveError}</p>{/if}
	</header>

	{#if !isOwner}
		<p class="text-sm text-muted-foreground">You don't have access to this page. Ask an owner for access.</p>
	{:else if loadState === 'pending'}
		<p role="status" class="text-sm text-muted-foreground">Loading settings…</p>
	{:else if loadState === 'error'}
		<div class="space-y-2">
			<p role="alert" class="text-sm text-destructive">{loadError}</p>
			<Button size="sm" variant="outline" onclick={loadSettings}>Retry</Button>
		</div>
	{:else}
		<div class="space-y-7 compact:space-y-5">
			<form id={settingsFormId} class="space-y-7 compact:space-y-5" onsubmit={handleSubmit} novalidate>
				{#if isAPI}
					<SettingsSection title="Public Content API">
						<SettingsRow label="Public API enabled" control="settings-public-api" hint="Serve published content to your frontend. Signed preview links work independently." hintId="settings-public-api-help"
							info={'Anyone can read published posts and pages when this is on. Turn it off to require a server-side key with content:read. Drafts stay private unless you share a signed preview link.'}>
							<Checkbox id="settings-public-api" bind:checked={publicApiEnabled} aria-describedby="settings-public-api-help" />
							{#if fieldErrors.public_api_enabled}<p class="text-xs text-destructive">{fieldErrors.public_api_enabled}</p>{/if}
						</SettingsRow>
						<SettingsRow label="CORS origins" control="settings-cors-origins" hint="One frontend origin per line." hintId="settings-cors-help"
							info={'If your website loads content directly in the browser from a different origin, add the website’s address here. Include http or https and any custom port. Leave out paths like /blog. Server-side requests do not need this setting.'}
							example={'https://example.com\nhttps://www.example.com\nhttp://localhost:3000'}>
							<Textarea id="settings-cors-origins" class="min-h-20 font-mono text-xs" placeholder={'https://example.com\nhttps://www.example.com'}
								bind:value={corsOriginsText} aria-invalid={!!fieldErrors.cors_origins} aria-describedby="settings-cors-help" />
							{#if fieldErrors.cors_origins}<p class="text-xs text-destructive">{fieldErrors.cors_origins}</p>{/if}
						</SettingsRow>
						{#if baseline?.public_api_enabled}
							<SettingsRow label="Content endpoints"
								info={'Open either link to see the published content your website can fetch. Posts JSON lists articles. Pages JSON lists standalone pages such as About. Use page and per_page to load more results.'}
								example={'/api/v1/posts?page=2&per_page=10'}>
								<div class="flex flex-wrap items-center gap-2">
									<Button variant="outline" size="sm" href="/api/v1/posts" target="_blank" rel="noopener noreferrer">Posts JSON</Button>
									<Button variant="outline" size="sm" href="/api/v1/pages" target="_blank" rel="noopener noreferrer">Pages JSON</Button>
								</div>
							</SettingsRow>
						{/if}
					</SettingsSection>

					<SettingsSection title="Draft preview">
						<SettingsRow label="Preview URL template" control="settings-preview-url-template"
							hint={'Include {token} and {slug}. Use {collection} to distinguish posts from pages.'} hintId="settings-preview-help"
							info={'Use a preview route your website already handles. PocketPress replaces {token} with a temporary access code, {slug} with the entry’s URL name and {collection} with posts or pages. Keep the generated link private.'}
							example={'https://example.com/preview/{collection}/{slug}?token={token}'}>
							<Input id="settings-preview-url-template" class="font-mono text-xs" type="text" bind:value={previewUrlTemplate}
								aria-invalid={!!fieldErrors.preview_url_template} aria-describedby="settings-preview-help settings-preview-example" />
							<code id="settings-preview-example" class="block break-all text-[11px] leading-relaxed text-muted-foreground">https://example.com/api/preview?token={'{token}'}&slug={'{slug}'}</code>
							{#if fieldErrors.preview_url_template}<p class="text-xs text-destructive">{fieldErrors.preview_url_template}</p>{/if}
						</SettingsRow>
					</SettingsSection>

					<SettingsSection title="Feeds & sitemap">
						<SettingsRow label="Post URL template" control="settings-post-url-template"
							hint={'Include {slug}. Leave blank to disable post feeds.'} hintId="settings-post-url-help"
							info={'Use the public address of a blog post and replace its last part with {slug}. PocketPress uses this pattern for RSS, Atom and the sitemap. Leave it empty to turn off post feeds.'}
							example={'https://example.com/blog/{slug}\n→ https://example.com/blog/first-post'}>
							<Input id="settings-post-url-template" class="font-mono text-xs" placeholder="https://example.com/blog/{'{slug}'}"
								bind:value={postUrlTemplate} aria-invalid={!!fieldErrors.post_url_template} aria-describedby="settings-post-url-help" />
							{#if fieldErrors.post_url_template}<p class="text-xs text-destructive">{fieldErrors.post_url_template}</p>{/if}
						</SettingsRow>
						<SettingsRow label="Page URL template" control="settings-page-url-template"
							hint={'Include {slug} to add published pages to the sitemap.'} hintId="settings-page-url-help"
							info={'Set the address pattern for standalone pages to include them in your sitemap. Replace the page name with {slug}. Leave this empty to omit pages from the sitemap.'}
							example={'https://example.com/{slug}\n→ https://example.com/about'}>
							<Input id="settings-page-url-template" class="font-mono text-xs" placeholder="https://example.com/{'{slug}'}"
								bind:value={pageUrlTemplate} aria-invalid={!!fieldErrors.page_url_template} aria-describedby="settings-page-url-help" />
							{#if fieldErrors.page_url_template}<p class="text-xs text-destructive">{fieldErrors.page_url_template}</p>{/if}
						</SettingsRow>
						{#if baseline?.public_api_enabled && (baseline.post_url_template || baseline.page_url_template)}
							<SettingsRow label="Discovery links"
								info={'Share the RSS or Atom URL with readers who want updates in a feed reader. Submit the sitemap URL to search engines so they can discover your published links. Save any template changes first.'}>
								<div class="flex flex-wrap gap-2">
									{#if baseline.post_url_template}
										<Button variant="outline" size="sm" href="/api/v1/feed.xml" target="_blank" rel="noopener noreferrer">RSS feed</Button>
										<Button variant="outline" size="sm" href="/api/v1/atom.xml" target="_blank" rel="noopener noreferrer">Atom feed</Button>
									{/if}
									<Button variant="outline" size="sm" href="/api/v1/sitemap.xml" target="_blank" rel="noopener noreferrer">Sitemap</Button>
								</div>
							</SettingsRow>
						{/if}
					</SettingsSection>
				{:else}
					<SettingsSection title="Site information">
						<SettingsRow label="Site name" control="settings-site-name">
							<Input id="settings-site-name" bind:value={siteName} aria-invalid={!!fieldErrors.site_name} />
							{#if fieldErrors.site_name}<p class="text-xs text-destructive">{fieldErrors.site_name}</p>{/if}
						</SettingsRow>
						<SettingsRow label="Site URL" control="settings-site-url">
							<Input id="settings-site-url" type="url" placeholder="https://example.com" bind:value={siteUrl} aria-invalid={!!fieldErrors.site_url} />
							{#if fieldErrors.site_url}<p class="text-xs text-destructive">{fieldErrors.site_url}</p>{/if}
						</SettingsRow>
					</SettingsSection>
					<SettingsSection title="Regional settings">
						<SettingsRow label="Default language" control="settings-locale" hintId="default-language-help"
							hint="Used for new entries and the initial language filter in Posts and Pages.">
							<select id="settings-locale" bind:value={locale} aria-invalid={!!fieldErrors.locale}
								class="h-[var(--control-height-sm)] max-w-full rounded-md border border-control-border bg-control px-2 text-sm text-foreground">
								{#each defaultLanguageCodes as code (code)}
									<option value={code}>{languageName(code, profiles[code]?.label)}</option>
								{/each}
							</select>
							{#if fieldErrors.locale}<p class="text-xs text-destructive">{fieldErrors.locale}</p>{/if}
						</SettingsRow>
						<SettingsRow label="Multilingual publishing" control="multilingual-enabled" hintId="multilingual-help"
							hint="Enable translations and a language selector for posts and pages. Turning this off keeps existing translations.">
							<Checkbox id="multilingual-enabled" bind:checked={multilingual} />
						</SettingsRow>
						{#if multilingual}
						<SettingsRow label="Available languages" control="settings-available-locales" hint="Choose the languages you publish in.">
							<ul class="divide-y divide-border">
								{#each languageCodes as code (code)}
									<li class="flex flex-wrap items-center gap-2 py-2 text-sm">
										<span class="mr-auto">{languageName(code, profiles[code]?.label)}</span>
										{#if code === locale}<span class="text-xs text-muted-foreground">Default</span>{/if}
										{#if baseline?.multilingual_enabled && !hasUnsavedChanges && (baseline.available_locales ?? [baseline.locale]).includes(code)}
											<a class="text-xs underline underline-offset-2" href={'/settings/languages/' + encodeURIComponent(code)} aria-label={'Settings for ' + languageName(code, profiles[code]?.label)}>Settings</a>
										{:else}
											<span class="text-xs text-muted-foreground">Save to configure</span>
										{/if}
										{#if code !== locale}
											<button type="button" class="px-1 text-xs text-muted-foreground hover:text-foreground" aria-label={'Remove ' + languageName(code, profiles[code]?.label)} onclick={() => availableLocales = languageCodes.filter(item => item !== code)}>Remove</button>
										{/if}
									</li>
								{/each}
							</ul>
							<Button id="settings-available-locales" type="button" variant="outline" size="sm" aria-expanded={pickerOpen} onclick={() => { pickerOpen = !pickerOpen; languageSearch = ''; }}>Add language</Button>
							{#if pickerOpen}
								<div class="space-y-1 rounded-md border border-border p-2">
									<Input aria-label="Search languages" placeholder="Search languages…" bind:value={languageSearch} onkeydown={e => { if (e.key === 'Enter') e.preventDefault(); }} />
									<ul class="max-h-48 overflow-y-auto">
										{#each languageOptions as item (item.code)}
											<li><button type="button" class="w-full rounded-sm px-2 py-1.5 text-left text-sm hover:bg-accent focus-visible:bg-accent" onclick={() => { availableLocales = [...languageCodes, item.code]; pickerOpen = false; languageSearch = ''; document.getElementById('settings-available-locales')?.focus(); }}>{item.label}</button></li>
										{:else}
											<li class="p-2 text-xs text-muted-foreground">No matching languages.</li>
										{/each}
									</ul>
								</div>
							{/if}
							{#if fieldErrors.available_locales}<p class="text-xs text-destructive">{fieldErrors.available_locales}</p>{/if}
						</SettingsRow>
						{/if}
						<SettingsRow label="Require review before publish" control="settings-require-review"
							hint="Show the review queue and require approval for drafts. Leave off to publish in one click." hintId="settings-require-review-help">
							<Checkbox id="settings-require-review" aria-describedby="settings-require-review-help" bind:checked={requireReview} />
						</SettingsRow>
						<SettingsRow label="Timezone" control="settings-timezone">
							<Select id="settings-timezone" label="Timezone" value={timezone} items={timezoneOptions}
								triggerClass="h-[var(--field-height)] w-full text-[length:var(--control-font-size)] font-normal"
								invalid={!!fieldErrors.timezone} onValueChange={(value) => { timezone = value; }} />
							{#if fieldErrors.timezone}<p class="text-xs text-destructive">{fieldErrors.timezone}</p>{/if}
						</SettingsRow>
					</SettingsSection>
				{/if}
			</form>
			{#if !isAPI}
				<AdminBrandingSettings bind:adminTitle titleError={fieldErrors.admin_title} formId={settingsFormId} />
			{/if}
		</div>
	{/if}
</div>
