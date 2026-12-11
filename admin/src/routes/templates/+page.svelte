<script lang="ts">
	/**
	 * Content duplication templates (v0.3): list, create by name, delete,
	 * and "Use template" which mints a draft and opens the editor.
	 */
	import { auth } from '$lib/auth.svelte';
	import MediaPicker from '$lib/components/media/MediaPicker.svelte';
	import TemplateFields from './TemplateFields.svelte';
	import { listCustomFieldGroups, saveCustomFieldGroup, type CustomFieldGroup, type CustomFieldDefinition } from '$lib/api';
	import { tick } from 'svelte';
	import { goto } from '$app/navigation';
	import * as Card from '$lib/components/ui/card/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import {
		ApiError,
		createPostFromTemplate,
		createTemplate,
		deleteTemplate,
		listTemplates,
		type PostTemplate
	} from '$lib/api';

	type LoadState = 'pending' | 'success' | 'error';

	let templates = $state<PostTemplate[]>([]);
	let loadState = $state<LoadState>('pending');
	let loadError = $state('');

	let newName = $state('');
	let newDescription = $state('');
	let fields = $state<CustomFieldDefinition[]>([]);
	let categoryIds = $state<string[]>([]);
	let editingTemplate = $state<PostTemplate | null>(null);
	let existing = $state<CustomFieldGroup>();
	let editingFields = $state<CustomFieldDefinition[]>([]);
	let editingCategories = $state<string[]>([]);
	let configuring = $state(false);
	let settingsError = $state('');
	async function configure(template: PostTemplate) {
		editingTemplate = template;
		existing = undefined;
		settingsError = '';
		configuring = true;
		try {
			const result = await listCustomFieldGroups('post');
			existing = result.groups.find(g => g.template_id === template.id);
			editingFields = JSON.parse(JSON.stringify(existing?.fields ?? []));
			editingCategories = [...existing?.category_ids ?? []];
		} catch { settingsError = 'Unable to open template settings.'; editingTemplate = null; }
		finally { configuring = false; }
	}
	async function saveConfiguration(event: SubmitEvent) {
		event.preventDefault();
		if (!editingTemplate || configuring) return;
		configuring = true;
		settingsError = '';
		try {
			await saveCustomFieldGroup({id:existing?.id ?? '', kind:'post', name:editingTemplate.name,
				template_id:editingTemplate.id, fields:editingFields, category_ids:editingCategories});
			editingTemplate = null;
		} catch (err) { settingsError = templateError(err); }
		finally { configuring = false; }
	}
	function templateError(err: unknown) {
		return err instanceof ApiError && err.details ? Object.values(err.details).join(' ') : describeError(err);
	}
	let newTitle = $state('');
	let creating = $state(false);
	let createError = $state('');
	let createFieldErrors = $state<Record<string, string>>({});

	// With no templates the form is the page: it is the only thing to do
	// here. Once there are some, it stays out of the way until asked for.
	let formOpen = $state(false);
	let nameField = $state<HTMLInputElement | null>(null);
	const isEmpty = $derived(loadState === 'success' && templates.length === 0);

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

	async function handleCreate(event: SubmitEvent) {
		event.preventDefault();
		createError = '';
		createFieldErrors = {};
		creating = true;
		try {
			const { template } = await createTemplate({
				name: newName,
				...(fields.length || categoryIds.length ? {field_group:{fields, category_ids:categoryIds}} : {}),
				description: newDescription || undefined,
				title: newTitle || undefined
			});
			templates = [...templates, template].sort((a, b) =>
				a.name.localeCompare(b.name, undefined, { sensitivity: 'base' })
			);
			closeForm();
		} catch (err) {
			if (err instanceof ApiError && err.code === 'validation_failed') {
				createFieldErrors = err.details ?? {};
			}
			createError = templateError(err);
		} finally {
			creating = false;
		}
	}

	async function openForm() {
		formOpen = true;
		await tick();
		nameField?.focus();
	}

	function closeForm() {
		formOpen = false;
		fields = [];
		categoryIds = [];
		newName = '';
		newDescription = '';
		newTitle = '';
		createError = '';
		createFieldErrors = {};
	}

	async function handleUse(template: PostTemplate) {
		rowError = { ...rowError, [template.id]: '' };
		usingId = template.id;
		try {
			const { post } = await createPostFromTemplate(template.id);
			await goto(`/posts/${post.id}`);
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

{#snippet templateForm(cancellable: boolean)}
	<form class="grid max-w-xl gap-4" onsubmit={handleCreate}>
		<div class="grid gap-1.5">
			<Label for="template-name">Name</Label>
			<Input
				id="template-name"
				bind:ref={nameField}
				bind:value={newName}
				aria-invalid={!!createFieldErrors.name}
				required
			/>
			{#if createFieldErrors.name}
				<p class="text-xs text-destructive">{createFieldErrors.name}</p>
			{/if}
		</div>
		<div class="grid gap-1.5">
			<Label for="template-description">Description</Label>
			<Input id="template-description" bind:value={newDescription} aria-describedby="template-description-help" />
			<p id="template-description-help" class="text-xs text-stone-500">Optional. Shown in this list so you can tell templates apart.</p>
			{#if createFieldErrors.description}
				<p class="text-xs text-destructive">{createFieldErrors.description}</p>
			{/if}
		</div>
		<div class="grid gap-1.5">
			<Label for="template-title">Starting title</Label>
			<Input
				id="template-title"
				bind:value={newTitle}
				placeholder="e.g. Changelog: "
				aria-invalid={!!createFieldErrors.title}
				aria-describedby="template-title-help"
			/>
			<p id="template-title-help" class="text-xs text-stone-500">Optional. Every draft made from this template begins with it.</p>
			{#if createFieldErrors.title}
				<p class="text-xs text-destructive">{createFieldErrors.title}</p>
			{/if}
		</div>
		{#if auth.user?.role === 'owner'}<TemplateFields bind:fields bind:categoryIds saving={creating} />{/if}
		{#if createError}
			<p class="text-sm text-destructive" role="alert">{createError}</p>
		{/if}
		<div class="flex flex-wrap items-center gap-2">
			<Button type="submit" variant="primary" disabled={creating}>
				{creating ? 'Creating…' : 'Create template'}
			</Button>
			{#if cancellable}
				<Button type="button" variant="ghost" disabled={creating} onclick={closeForm}>Cancel</Button>
			{/if}
		</div>
	</form>
{/snippet}

<header class="mb-6 flex flex-wrap items-start justify-between gap-x-4 gap-y-3 pt-2">
	<div class="min-w-0">
		<h1 class="pp-page-title">Templates</h1>
		<p class="mt-2 text-[13px] text-stone-500">
			Save a post’s structure once. Pick a template to open a new draft with its content ready to edit.
		</p>
	</div>
	<div class="flex flex-wrap items-center gap-2">
		<Button href="/posts" size="sm" variant="outline">Choose an existing post</Button>
		{#if loadState === 'success' && !isEmpty && !formOpen}
		<Button size="sm" variant="primary" onclick={openForm}>New template</Button>
		{/if}
	</div>
</header>

{#if settingsError}<p class="mb-2 text-sm text-destructive" role="alert">{settingsError}</p>{/if}
{#if editingTemplate}
	<form class="mb-5 grid gap-4 rounded-lg border border-border bg-card p-4" onsubmit={saveConfiguration}>
		<h2 class="text-sm font-semibold">{editingTemplate.name} · Fields &amp; categories</h2>
		{#if !configuring}
			<TemplateFields bind:fields={editingFields} bind:categoryIds={editingCategories} {existing} />
			<div class="flex gap-2"><Button type="submit" size="sm" variant="primary">Save settings</Button><Button type="button" size="sm" onclick={() => editingTemplate = null}>Cancel</Button></div>
		{:else}<p class="text-xs text-muted-foreground" role="status">Loading…</p>{/if}
	</form>
{/if}
<MediaPicker />
{#if loadState === 'pending'}
	<p class="text-sm text-stone-400" role="status">Loading templates…</p>
{:else if loadState === 'error'}
	<p class="text-sm text-destructive" role="alert">{loadError}</p>
{:else if isEmpty}
	<Card.Root>
		<Card.Header>
			<Card.Title class="text-sm font-medium text-stone-700">Create your first template</Card.Title>
			<Card.Description>
				For a blank template, enter a name below. To reuse a post’s body, cover and categories, open the post and choose Save as template.
			</Card.Description>
		</Card.Header>
		<Card.Content>
			{@render templateForm(false)}
		</Card.Content>
	</Card.Root>
{:else}
	{#if formOpen}
		<Card.Root class="mb-6">
			<Card.Header>
				<Card.Title class="text-sm font-medium text-stone-700">New template</Card.Title>
			</Card.Header>
			<Card.Content>
				{@render templateForm(true)}
			</Card.Content>
		</Card.Root>
	{/if}

	<Card.Root>
		<Card.Header>
			<Card.Title class="text-sm font-medium text-stone-700">All templates</Card.Title>
		</Card.Header>
		<Card.Content>
			<ul class="divide-y divide-stone-100">
				{#each templates as template (template.id)}
					<li class="flex flex-wrap items-start justify-between gap-3 py-3">
						<div class="min-w-0 flex-1">
							<p class="text-sm font-medium text-stone-900">{template.name}</p>
							{#if template.description}
								<p class="mt-0.5 text-xs text-stone-500">{template.description}</p>
							{/if}
							<p class="mt-1 text-xs text-stone-400">
								{#if template.title}
									Starts as “{template.title}”
								{:else}
									Starts as “Untitled”
								{/if}
								· {template.categories.length} categories · {template.tags.length} tags
							</p>
							{#if rowError[template.id]}
								<p class="mt-1 text-xs text-destructive">{rowError[template.id]}</p>
							{/if}
						</div>
						<div class="flex flex-wrap items-center gap-2">
							<Button
								size="sm"
								disabled={usingId === template.id || !!rowBusy[template.id]}
								onclick={() => handleUse(template)}
							>
								{usingId === template.id ? 'Creating…' : 'Create draft'}
							</Button>
							{#if auth.user?.role === 'owner'}<Button size="sm" variant="outline" disabled={configuring} onclick={() => configure(template)}>Fields &amp; categories</Button>{/if}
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
