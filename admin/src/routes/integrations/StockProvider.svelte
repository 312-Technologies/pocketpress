<script lang="ts">
	import { adminFetch } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';

	let { provider, name, keyURL, connected = $bindable() }: {
		provider: 'unsplash' | 'pexels';
		name: string;
		keyURL: string;
		connected: boolean;
	} = $props();

	let token = $state('');
	let error = $state('');
	let busy = $state(false);
	let removing = $state(false);
	const keyLabel = $derived(name + (provider === 'unsplash' ? ' access key' : ' API key'));

	async function update(method: 'PUT' | 'DELETE') {
		if (busy) return;
		busy = true;
		error = '';
		try {
			await adminFetch('/integrations/' + provider, {
				method, body: method === 'PUT' ? JSON.stringify({ token: token.trim() }) : undefined
			});
			connected = method === 'PUT';
			removing = false;
			token = '';
		} catch (err) {
			error = err instanceof Error ? err.message : 'Unable to update ' + name + '.';
		} finally {
			busy = false;
		}
	}
</script>

<form class="space-y-3 border-t border-border p-5 compact:p-4" aria-label={name}
	onsubmit={event => { event.preventDefault(); if (!removing && token.trim()) void update('PUT'); }}>
	<div class="flex items-center justify-between gap-3">
		<h3 class="font-semibold">{name}</h3>
		{#if connected}
			<a href={'/media?stock=' + provider} class="underline">Browse photos</a>
		{:else}
			<a class="underline" href={keyURL} target="_blank" rel="noreferrer">Get a key</a>
		{/if}
	</div>
	<p class="text-muted-foreground">
		{provider === 'unsplash' ? 'Photos stay on Unsplash with links to the photographers.' : 'Import photos into your media library.'}
	</p>
	{#if removing}
		<p>Disconnect {name}? Existing images stay in Media.</p>
		<Button size="sm" disabled={busy} onclick={() => removing = false}>Cancel</Button>
		<Button size="sm" variant="destructive" disabled={busy} onclick={() => update('DELETE')}>Confirm disconnect</Button>
	{:else}
		<label class="block space-y-1.5">
			<span>{keyLabel}</span>
			<Input type="password" autocomplete="new-password" bind:value={token} required disabled={busy}
				placeholder={connected ? 'Leave unchanged or enter a replacement key' : 'Enter your key'} />
		</label>
		<div class="flex flex-wrap items-center gap-2">
			<Button type="submit" size="sm" disabled={busy || !token.trim()}>{connected ? 'Replace key' : 'Connect ' + name}</Button>
			{#if connected}
				<Button size="sm" variant="ghost" disabled={busy} onclick={() => removing = true}>Disconnect</Button>
			{/if}
		</div>
	{/if}
	{#if error}<p role="alert" class="text-destructive">{error}</p>{/if}
</form>
