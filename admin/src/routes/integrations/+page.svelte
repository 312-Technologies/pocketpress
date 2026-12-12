<script lang="ts">
	import { onMount } from 'svelte';
	import { auth } from '$lib/auth.svelte';
	import { adminFetch } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Card } from '$lib/components/ui/card/index.js';
	import Icon from '$lib/components/ui/icon/Icon.svelte';
	import StockProvider from './StockProvider.svelte';

	type Data = {
		settings: { pexels: boolean; unsplash: boolean };
		storage: { driver: string; available: boolean; max_upload_mb: number };
	};
	const isOwner = $derived(auth.user?.role === 'owner');
	let data = $state<Data>();
	let error = $state('');

	async function load() {
		error = '';
		try {
			data = await adminFetch<Data>('/integrations');
		} catch (err) {
			error = err instanceof Error ? err.message : 'Unable to load integrations.';
		}
	}
	onMount(() => { if (isOwner) void load(); });
</script>

<svelte:head><title>Integrations</title></svelte:head>

<h1 class="pp-page-title mb-5">Integrations</h1>
{#if !isOwner}
	<p class="text-sm text-muted-foreground">Only the site owner can manage integrations.</p>
{:else if error}
	<p class="text-sm text-destructive" role="alert">{error} <Button size="sm" onclick={load}>Retry</Button></p>
{:else if data}
	<div class="grid min-w-0 items-start gap-5 text-[13px] lg:grid-cols-[minmax(0,1.3fr)_minmax(0,1fr)]">
		<Card>
			<h2 class="flex items-center gap-2 p-5 text-sm font-semibold compact:p-4"><Icon name="mediaImage" /> Stock images</h2>
			<StockProvider provider="unsplash" name="Unsplash" keyURL="https://unsplash.com/developers" bind:connected={data.settings.unsplash} />
			<StockProvider provider="pexels" name="Pexels" keyURL="https://www.pexels.com/api/" bind:connected={data.settings.pexels} />
		</Card>
		<Card class="space-y-4 p-5 compact:p-4">
			<h2 class="flex items-center gap-2 text-sm font-semibold"><Icon name="database" /> Media storage</h2>
			<dl class="space-y-2.5">
				<div class="flex justify-between gap-3"><dt class="text-muted-foreground">New uploads</dt>
					<dd class="font-medium">{data.storage.driver === 's3' ? 'S3-compatible storage' : 'Local disk'}</dd>
				</div>
				<div class="flex justify-between gap-3"><dt class="text-muted-foreground">Upload limit</dt><dd>{data.storage.max_upload_mb} MB</dd></div>
			</dl>
			{#if !data.storage.available}<p role="alert" class="text-destructive">The selected storage driver is unavailable.</p>{/if}
			<Button href="/media" size="sm">Open media library</Button>
		</Card>
	</div>
{:else}
	<p role="status" class="text-sm text-muted-foreground">Loading integrations…</p>
{/if}
