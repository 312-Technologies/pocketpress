<script lang="ts">
	import { onMount } from 'svelte';
	import { Dialog } from 'bits-ui';
	import { getSettings, listPosts, type PostSummary } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { validBookmarkURL, type Bookmark } from './lexical/bookmark-node';

	let { initial, onSave, onClose, onRemove }: {
		initial?: Bookmark; onSave: (value: Bookmark) => void; onClose: () => void; onRemove: () => void;
	} = $props();
	let card = $state<Bookmark>({ title: '', url: '', label: '', description: '' });
	let query = $state('');
	let results = $state<PostSummary[]>([]);
	let template = $state('');
	let waitingForTemplate = $state(true);
	let searching = $state(true);
	let loading = $state(true);
	let error = $state(false);
	let missingURL = $state(false);
	const input = 'mt-1 block w-full rounded-md border border-input bg-background px-3 py-2 text-sm font-normal';
	onMount(() => {
		if (initial) {
			card = { ...initial };
			searching = false;
		}
		void getSettings().then(({settings}) => { template = settings.post_url_template ?? ''; }).catch(() => {}).finally(() => { waitingForTemplate = false; });
	});

	$effect(() => {
		if (!searching) return;
		const search = query.trim();
		loading = true;
		error = false;
		let stale = false;
		const timer = setTimeout(async () => {
			try {
				const response = await listPosts({ kind: 'post', status: 'published', per_page: 8, search });
				if (!stale) results = response.posts.filter(post => post.status === 'published');
			} catch {
				if (!stale) error = true;
			} finally {
				if (!stale) loading = false;
			}
		}, search ? 200 : 0);
		return () => { stale = true; clearTimeout(timer); };
	});

	function choose(post: PostSummary) {
		card.title = post.title;
		card.description = (post.excerpt || '').slice(0, 320);
		card.url = template.includes('{slug}') ? template.replaceAll('{slug}', encodeURIComponent(post.slug)) : '';
		missingURL = !card.url;
		searching = false;
	}
	function save() {
		if (!card.title.trim() || !validBookmarkURL(card.url.trim())) return;
		onSave({ ...card });
	}
</script>

<Dialog.Root open={true} onOpenChange={open => { if (!open) onClose(); }}>
	<Dialog.Portal>
		<Dialog.Overlay class="fixed inset-0 z-50 bg-[var(--theme-overlay)]" />
		<Dialog.Content class="fixed left-1/2 top-1/2 z-50 max-h-[90dvh] w-[min(31rem,calc(100vw-2rem))] -translate-x-1/2 -translate-y-1/2 overflow-auto rounded-xl border border-border bg-card p-5 text-foreground shadow-lg">
			<Dialog.Title class="text-base font-semibold">{initial ? 'Edit bookmark' : 'Bookmark card'}</Dialog.Title>
			<Dialog.Description class="mb-4 mt-1 text-sm text-muted-foreground">Link to another part of your series or a related article.</Dialog.Description>
			{#if searching}
				<input class={input} type="search" aria-label="Search published posts" placeholder="Search published posts…" bind:value={query} />
				<div class="my-2 max-h-56 overflow-auto">
					{#if loading || waitingForTemplate}
						<p class="p-3 text-sm text-muted-foreground" role="status">Finding posts…</p>
					{:else if error}
						<p class="p-3 text-sm" role="alert">Couldn’t load posts. Enter the link below.</p>
					{:else}
						{#each results as post (post.id)}
							<button type="button" class="grid w-full rounded-md p-2 text-left hover:bg-accent focus-visible:bg-accent" onclick={() => choose(post)}>
								<span class="truncate text-sm font-medium">{post.title}</span>
								<span class="truncate text-xs text-muted-foreground">{post.slug}</span>
							</button>
						{:else}
							<p class="p-3 text-sm text-muted-foreground">No matching posts.</p>
						{/each}
					{/if}
				</div>
				<Button type="button" variant="outline" size="sm" onclick={() => { searching = false; }}>Enter a link</Button>
			{:else}
				<button type="button" class="text-xs underline underline-offset-4" onclick={() => { searching = true; }}>Choose another post</button>
			{/if}
			{#if !searching}
				<div class="mt-4 grid gap-3 text-xs font-medium">
					<label>URL<input class={input} bind:value={card.url} placeholder="https://example.com/blog/part-2" /></label>
					{#if card.url && !validBookmarkURL(card.url.trim())}
						<p class="text-destructive" role="alert">Enter an HTTP(S) URL or a path starting with /.</p>
					{:else if missingURL && !card.url}
						<p class="text-muted-foreground">Enter the public URL. Set a post URL template in Settings to fill it automatically.</p>
					{/if}
					<label>Card title<input class={input} bind:value={card.title} placeholder="Article title" /></label>
					<label>Series label<input class={input} bind:value={card.label} placeholder="e.g. Part 2 of 6" /></label>
					<div class="flex flex-wrap gap-1.5">
						{#each ['Previous part', 'Next part', 'Series overview'] as label}
							<button type="button" class="rounded-full border px-2 py-1 text-muted-foreground hover:bg-accent" onclick={() => { card.label = label; }}>{label}</button>
						{/each}
					</div>
					<label>Description<textarea class={input} rows="2" bind:value={card.description} placeholder="Optional summary"></textarea></label>
				</div>
			{/if}
			<div class="mt-5 flex items-center justify-end gap-2">
				{#if initial}<button type="button" class="mr-auto text-xs text-destructive" onclick={onRemove}>Remove card</button>{/if}
				<Button type="button" variant="ghost" size="sm" onclick={onClose}>Cancel</Button>
				{#if !searching}
					<Button type="button" size="sm" disabled={!card.title.trim() || !validBookmarkURL(card.url.trim())} onclick={save}>{initial ? 'Save changes' : 'Insert card'}</Button>
				{/if}
			</div>
		</Dialog.Content>
	</Dialog.Portal>
</Dialog.Root>
