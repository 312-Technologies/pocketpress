<script lang="ts">
	import { adminFetch, getSettings } from '$lib/api';
	import { onMount } from 'svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import Checkbox from '$lib/components/ui/checkbox/checkbox.svelte';
	import Icon from '$lib/components/ui/icon/Icon.svelte';
	import type { Config } from './metrics';

	let { config, saved }: { config: Config; saved: (c: Config) => void } = $props();
	let origin = $state('');
	let country = $state(false);
	let busy = $state(false);
	let error = $state('');
	let notice = $state('');
	let copied = $state(false);
	const snippet = $derived('<script defer crossorigin="anonymous" src="' + window.location.origin + '/analytics.js"><' + '/script>');
	onMount(() => {
		origin = config.settings.origin;
		country = config.settings.country_header;
		if (!origin) getSettings().then(({settings}) => {
			const suggested = new URL(settings.post_url_template || settings.page_url_template || settings.site_url).origin;
			if (!origin && suggested !== window.location.origin && /^https?:/.test(suggested)) origin = suggested;
		}).catch(() => {});
	});
	async function update(enabled: boolean) {
		busy = true;
		notice = error = '';
		try {
			const data = await adminFetch<Config>('/analytics/settings', {
				method: 'PUT', body: JSON.stringify({ enabled, origin: enabled ? origin.trim() : config.settings.origin, country_header: enabled && country })
			});
			origin = data.settings.origin;
			country = data.settings.country_header;
			notice = enabled ? 'Settings saved.' : 'Tracking is off.';
			saved(data);
		} catch (e) { error = e instanceof Error ? e.message : 'Unable to save settings.'; }
		finally { busy = false; }
	}
	async function copy() {
		try {
			await navigator.clipboard.writeText(snippet);
			copied = true;
			setTimeout(() => copied = false, 2000);
		} catch { error = 'Select the script and copy it manually.'; }
	}
</script>

<div class="grid items-start gap-4 lg:grid-cols-2">
	<form onsubmit={e => { e.preventDefault(); void update(true); }} class="space-y-4 rounded-xl border border-border bg-card p-5 sm:p-6">
		<div>
			<h2 class="text-base font-semibold tracking-tight">1. Connect your site</h2>
			<p class="mt-1 text-[13px] leading-relaxed text-muted-foreground">Use the address readers visit. Only this origin can send page views.</p>
		</div>
		<label class="grid gap-1.5 text-[13px] font-medium">Website URL
			<Input type="url" required placeholder="https://example.com" bind:value={origin} disabled={busy} />
		</label>
		{#if config.proxy_configured}
			<label class="flex items-start gap-2 text-[13px]">
				<Checkbox bind:checked={country} disabled={busy} />
				<span>Use Cloudflare country codes
					<span class="mt-1 block text-xs text-muted-foreground">Only enable this if your proxy replaces incoming CF-IPCountry headers.</span>
				</span>
			</label>
		{/if}
		<div class="flex flex-wrap gap-2">
			<Button type="submit" variant="primary" disabled={busy}>{busy ? 'Saving…' : config.settings.enabled ? 'Save changes' : 'Enable Analytics'}</Button>
			{#if config.settings.enabled}<Button type="button" variant="outline" disabled={busy} onclick={() => update(false)}>Disable</Button>{/if}
		</div>
		{#if notice}<p class="text-sm" role="status">{notice}</p>{/if}
		{#if error}<p class="text-sm text-destructive" role="alert">{error}</p>{/if}
	</form>
	<section class="space-y-4 rounded-xl border border-border bg-card p-5 sm:p-6">
		<div>
			<h2 class="text-base font-semibold tracking-tight">2. Add the script</h2>
			<p class="mt-1 text-[13px] leading-relaxed text-muted-foreground">Paste this once in your website’s shared &lt;head&gt;. Deploy your site, then open a public page.</p>
		</div>
		<pre class="rounded-lg border border-border bg-background p-3 text-[13px] leading-relaxed wrap-anywhere whitespace-pre-wrap select-all"><code>{snippet}</code></pre>
		<div class="flex flex-wrap items-center gap-3">
			<Button variant="outline" onclick={copy}><Icon name={copied ? 'check' : 'copy'} />{copied ? 'Copied' : 'Copy script'}</Button>
			<span class="text-xs text-muted-foreground" role="status">{!config.settings.enabled ? 'Tracking is off' : config.last_view ? 'Last view · ' + new Date(config.last_view).toLocaleString() : 'Waiting for first page view…'}</span>
		</div>
	</section>
</div>
<details class="mt-5 rounded-lg border border-border px-4 py-3 text-[13px]">
	<summary class="cursor-pointer font-medium">Content matching and privacy</summary>
	<div class="mt-3 max-w-3xl space-y-2 leading-relaxed text-muted-foreground">
		<p>Set post and page URL templates in <a class="underline" href="/settings/api">API &amp; Preview</a>. For custom routes, add <code>data-pp-content-id="CONTENT_ID"</code> to the current article. Unmatched URLs still appear under Pages.</p>
		<p>Visitors are daily estimates. The script uses no cookies and skips query strings. Page paths and daily pseudonyms are kept for 60 days. Keep the script off private pages or mark them with <code>data-pp-ignore</code>.</p>
		<p>Behind a reverse proxy, configure trusted proxies for accurate visitor counts. Country data requires a trusted proxy that supplies country codes.</p>
	</div>
</details>
