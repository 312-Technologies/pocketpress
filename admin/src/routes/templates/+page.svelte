<script lang="ts">
	import TemplateChooser from '$lib/components/posts/TemplateChooser.svelte';
	import { goto } from '$app/navigation';
	import * as Card from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { ApiError, createPostFromTemplate, deleteTemplate, listTemplates, type PostTemplate } from '$lib/api';

	type LoadState = 'pending' | 'success' | 'error';

	let templates = $state<PostTemplate[]>([]);
	let loadState = $state<LoadState>('pending');
	let loadError = $state('');

	let rowBusy = $state<Record<string, boolean>>({});
	let rowError = $state<Record<string, string>>({});
	let confirmDeleteId = $state<string | null>(null);
	let usingId = $state<string | null>(null);

	async function loadTemplates() {
		loadState = 'pending';
		try {
			const { templates: fetched } = await listTemplates();
			templates = fetched;
			loadState = 'success';
		} catch (err) {
			loadError = err instanceof Error ? err.message : 'Unable to load templates.';
			loadState = 'error';
		}
	}

	$effect(() => {
		loadTemplates();
	});

	function describeError(err: unknown): string {
		if (err instanceof ApiError) return err.message;
		return err instanceof Error ? err.message : 'Something went wrong.';
	}

	async function handleUse(template: PostTemplate) {
		rowError = { ...rowError, [template.id]: '' };
		usingId = template.id;
		try {
			const { post } = await createPostFromTemplate(template.id);
			await goto((template.kind === 'page' ? '/pages/' : '/posts/') + post.id);
		} catch (err) {
			rowError = { ...rowError, [template.id]: describeError(err) };
			usingId = null;
		}
	}

	async function handleDelete(id: string) {
		rowBusy = { ...rowBusy, [id]: true };
		rowError = { ...rowError, [id]: '' };
		try {
			await deleteTemplate(id);
			templates = templates.filter((t) => t.id !== id);
			confirmDeleteId = null;
		} catch (err) {
			rowError = { ...rowError, [id]: describeError(err) };
		} finally {
			rowBusy = { ...rowBusy, [id]: false };
		}
	}
</script>

<header class="mb-6 flex flex-wrap items-center justify-between gap-3">
	<h1 class="pp-page-title">Templates</h1>
	<TemplateChooser />
</header>

{#if loadState === 'pending'}
	<p class="text-sm text-muted-foreground" role="status">Loading templates…</p>
{:else if loadState === 'error'}
	<p class="text-sm text-destructive" role="alert">{loadError}</p>
{:else if !templates.length}
	<section class="rounded-xl border border-border bg-card px-5 py-12">
		<div class="mx-auto max-w-2xl text-center">
			<h2 class="text-lg font-semibold tracking-tight">Create your first template</h2>
			<p class="mt-1 mb-6 text-sm text-muted-foreground">Design a starting point in the editor, then reuse it for new drafts.</p>
			<div class="grid gap-3 sm:grid-cols-2"><TemplateChooser inline /></div>
			<p class="mt-6 text-xs text-muted-foreground">Already have a <a href="/posts" class="underline">post</a> or <a href="/pages" class="underline">page</a>? Open it and choose “Save as template”.</p>
		</div>
	</section>
{:else}
	<Card.Root>
		<Card.Header>
			<Card.Title class="text-sm font-medium text-stone-700">All templates</Card.Title>
		</Card.Header>
		<Card.Content>
			<ul class="divide-y divide-stone-100">
				{#each templates as template (template.id)}
					{@const editHref = '/templates/' + (template.kind ?? 'post') + '/' + encodeURIComponent(template.id)}
					<li class="flex flex-wrap items-start justify-between gap-3 py-3">
						<div class="min-w-0 flex-1">
							<div class="flex items-center gap-2">
								<span class="rounded border border-border px-1.5 py-0.5 text-xs text-muted-foreground">{template.kind === 'page' ? 'Page' : 'Post'}</span>
								<a class="truncate text-sm font-medium hover:underline" href={editHref}>{template.name}</a>
							</div>
							{#if template.description}
								<p class="mt-0.5 text-xs text-stone-500">{template.description}</p>
							{/if}
							<p class="mt-1 text-xs text-stone-400">
								{#if template.title}
									Starts as “{template.title}”
								{:else}
									Starts as “Untitled”
								{/if}
								{#if template.kind !== 'page'}· {template.categories.length} categories · {template.tags.length} tags{/if}
							</p>
							{#if rowError[template.id]}
								<p class="mt-1 text-xs text-destructive">{rowError[template.id]}</p>
							{/if}
						</div>
						<div class="flex flex-wrap items-center gap-2">
							<Button
								size="sm"
								disabled={!!usingId || !!rowBusy[template.id]}
								onclick={() => handleUse(template)}
							>
								{usingId === template.id ? 'Creating…' : 'Create draft'}
							</Button>
							<Button size="sm" variant="outline" href={editHref}>Edit template</Button>
							{#if confirmDeleteId === template.id}
								<span class="text-xs text-stone-600">Delete?</span>
								<Button
									variant="destructive"
									size="sm"
									disabled={!!rowBusy[template.id]}
									onclick={() => handleDelete(template.id)}
								>
									{rowBusy[template.id] ? 'Deleting…' : 'Confirm'}
								</Button>
								<Button
									variant="ghost"
									size="sm"
									disabled={!!rowBusy[template.id]}
									onclick={() => (confirmDeleteId = null)}
								>
									Cancel
								</Button>
							{:else}
								<Button
									variant="ghost"
									size="sm"
									disabled={!!rowBusy[template.id]}
									onclick={() => (confirmDeleteId = template.id)}
								>
									Delete
								</Button>
							{/if}
						</div>
					</li>
				{/each}
			</ul>
		</Card.Content>
	</Card.Root>
{/if}
