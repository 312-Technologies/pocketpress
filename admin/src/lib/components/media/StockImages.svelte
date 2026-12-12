<script lang="ts">
	import { onMount } from 'svelte';
	import { adminFetch, ApiError, type Media } from '$lib/api';
	import { auth } from '$lib/auth.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';

	type Photo = { id: number | string; alt: string; url: string; photographer: string; src: { medium: string } };
	type Results = { photos: Photo[]; total_results: number };
	type Provider = 'pexels' | 'unsplash';
	const sources: Provider[] = ['pexels', 'unsplash'];
	const names = { pexels: 'Pexels', unsplash: 'Unsplash' };
	let { folder, onClose, onImport, initialProvider = 'pexels' }: {
		initialProvider?: Provider;
		folder: string;
		onClose: () => void;
		onImport: (media: Media) => void;
	} = $props();

	let provider = $state<Provider>('pexels');
	const name = $derived(names[provider]);
	const path = $derived('/integrations/' + provider);
	let input = $state('');
	let query = $state('');
	let page = $state(1);
	let results = $state<Results>();
	let busy = $state(false);
	let importing = $state<number | string>();
	let disabled = $state(false);
	let error = $state('');

	async function search(q: string, next: number) {
		if (busy || importing) return;
		busy = true;
		disabled = false;
		error = '';
		try {
			const params = new URLSearchParams({ q, page: String(next) });
			results = await adminFetch<Results>(path + '/photos?' + params);
			query = q;
			page = next;
		} catch (err) {
			disabled = err instanceof ApiError && err.code === 'stock_disabled';
			error = err instanceof Error ? err.message : 'Unable to load photos.';
		} finally {
			busy = false;
		}
	}

	async function add(id: number | string) {
		if (busy || importing) return;
		error = '';
		importing = id;
		try {
			const { media } = await adminFetch<{ media: Media }>(path + '/import', {
				method: 'POST', body: JSON.stringify({ id, folder_id: folder })
			});
			onImport(media);
		} catch (err) {
			error = err instanceof Error ? err.message : 'Unable to import photo.';
		} finally {
			importing = undefined;
		}
	}

	function switchProvider(value: Provider) {
		provider = value;
		results = undefined;
		void search(input.trim(), 1);
	}

	onMount(() => {
		provider = initialProvider;
		void search('', 1).then(() => {
			if (disabled && provider === 'pexels') switchProvider('unsplash');
		});
	});
</script>

<section class="space-y-4 p-4 text-[13px]" aria-label="Stock images">
	<div class="flex flex-wrap items-center justify-between gap-2">
		<Button size="sm" disabled={!!importing} onclick={onClose}>← Media library</Button>
		<div class="flex items-center gap-1" role="group" aria-label="Photo provider">
			{#each sources as id}
				<Button size="sm" variant={provider === id ? 'primary' : 'ghost'} aria-pressed={provider === id}
					disabled={busy || !!importing} onclick={() => { if (provider !== id) switchProvider(id); }}>{names[id]}</Button>
			{/each}
		</div>
	</div>
	{#if disabled}
		{#if auth.user?.role === 'owner'}
			<Button size="sm" href="/integrations">Connect {name} in Integrations</Button>
		{:else}
			<p>The site owner can enable {name} in Integrations.</p>
		{/if}
	{:else}
		<div class="flex items-center gap-2">
			<Input bind:value={input} aria-label={"Search " + name} maxlength={200} placeholder={"Search " + name + " photos…"}
				onkeydown={event => { if (event.key === 'Enter') { event.preventDefault(); void search(input.trim(), 1); } }} />
			<Button variant="primary" disabled={busy || !!importing} onclick={() => search(input.trim(), 1)}>Search</Button>
		</div>
		{#if error}<p role="alert" class="text-destructive">{error}</p>{/if}
		{#if busy}<p role="status">Loading photos…</p>{/if}
		{#if results}
			<div class="grid grid-cols-2 gap-3 sm:grid-cols-3 xl:grid-cols-4">
				{#each results.photos as photo (photo.id)}
					<div class="min-w-0">
						<button type="button" class="group relative block aspect-[4/3] w-full overflow-hidden rounded-md bg-muted"
							aria-label={'Import photo by ' + photo.photographer} disabled={busy || !!importing} onclick={() => add(photo.id)}>
							<img src={photo.src.medium} alt={photo.alt} referrerpolicy="no-referrer" loading="lazy" class="size-full object-cover" />
							<span class="absolute right-2 bottom-2 rounded-md bg-black/75 px-2 py-1 text-xs text-white group-hover:bg-black">{importing === photo.id ? 'Importing…' : 'Import'}</span>
						</button>
						<p class="mt-1 truncate text-xs text-muted-foreground">
							<a href={photo.url} class="hover:underline" target="_blank" rel="noreferrer">{photo.photographer}</a>
							on <a class="hover:underline" target="_blank" rel="noreferrer"
								href={provider === 'unsplash' ? 'https://unsplash.com/?utm_source=pocketpress&utm_medium=referral' : 'https://www.pexels.com/'}>{name}</a>
						</p>
					</div>
				{:else}
					<p class="col-span-full">No photos found.</p>
				{/each}
			</div>
			<div class="flex justify-end gap-2">
				<Button size="sm" disabled={page === 1 || busy || !!importing} onclick={() => search(query, page - 1)}>Previous</Button>
				<Button size="sm" disabled={page * 12 >= results.total_results || page >= 1000 || busy || !!importing} onclick={() => search(query, page + 1)}>Next</Button>
			</div>
		{/if}
	{/if}
</section>
