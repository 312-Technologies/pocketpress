<script lang="ts">
	import { onMount } from 'svelte';
	import { listCustomFieldGroups, saveCustomFieldGroup, ApiError, type CustomFieldDefinition, type CustomFieldGroup, type CustomFieldGroupKind, type PostKind } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import SettingsDialog from '$lib/components/settings/SettingsDialog.svelte';
	import { mediaPicker } from '$lib/media-picker-state.svelte';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import Icon from '$lib/components/ui/icon/Icon.svelte';
	import Select from '$lib/components/ui/select/select.svelte';
	import MediaPicker from '$lib/components/media/MediaPicker.svelte';
	import { auth } from '$lib/auth.svelte';

	import FieldDefinitions from '$lib/components/posts/FieldDefinitions.svelte';

	const contentTypeLabels: Record<CustomFieldGroupKind, string> = {
		page: 'Pages', post: 'Posts', both: 'Posts and pages'
	};
	const contentTypes = Object.entries(contentTypeLabels).map(([value, label]) => ({ value, label }));
	let groups = $state<CustomFieldGroup[]>([]);
	let open = $state(false);
	let id = $state('');
	let name = $state('');
	let initialKind: PostKind = 'page';
	let kind = $state<CustomFieldGroupKind>('page');
	let rows = $state<CustomFieldDefinition[]>([]);
	let loading = $state(true);
	let loadError = $state('');
	let saving = $state(false);
	let error = $state('');
	let saved = $state(false);
	const isOwner = $derived(auth.user?.role === 'owner');
	const control = 'shadow-none focus-visible:ring-0';
	const selectControl = 'h-[var(--field-height)] w-full px-3 text-[length:var(--control-font-size)] font-normal';
	const savedGroup = $derived(groups.find((group) => group.id === id));
	const scopeOptions = $derived(savedGroup
		? contentTypes.filter(({ value }) => value === savedGroup.kind || value === 'both')
		: contentTypes);

	function edit(group?: CustomFieldGroup) {
		id = group?.id ?? '';
		name = group?.name ?? '';
		kind = group?.kind ?? initialKind;
		rows = group ? JSON.parse(JSON.stringify(group.fields)) : [{ key: '', label: '', type: 'text', required: false }];
		error = '';
		saved = false;
		open = true;
	}

	onMount(() => {
		if (!isOwner) return;
		const requested = new URLSearchParams(window.location.search).get('kind');
		initialKind = requested === 'post' ? 'post' : 'page';
		void loadGroups().then(() => {
			if (!loadError && (requested === 'post' || requested === 'page')) edit();
		});
		return () => { if (open && mediaPicker.open) mediaPicker.cancel(); };
	});

	async function loadGroups() {
		loading = true;
		loadError = '';
		try {
			groups = (await listCustomFieldGroups()).groups.filter(group => !group.template_id);
		} catch (err) {
			loadError = err instanceof Error ? err.message : 'Unable to load custom fields.';
		} finally {
			loading = false;
		}
	}

	function prepareField(field: CustomFieldDefinition): CustomFieldDefinition {
		return {
			...field,
			options: field.options?.map(value => value.trim()).filter(Boolean),
			fields: field.fields?.map(prepareField),
			layouts: field.layouts?.map(layout => ({ ...layout, fields: layout.fields.map(prepareField) }))
		};
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		if (saving || loading || loadError || !rows.length) return;
		error = '';
		saved = false;
		saving = true;
		try {
			const fields = rows.map(prepareField);
			const { group } = await saveCustomFieldGroup({ id, kind, name, fields });
			groups = id ? groups.map((item) => item.id === group.id ? group : item) : [...groups, group];
			open = false;
			saved = true;
		} catch (err) {
			error = err instanceof ApiError && err.details && typeof err.details === 'object'
				? Object.values(err.details).join(' ') : err instanceof Error ? err.message : 'Unable to save field group.';
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head><title>Custom Fields</title></svelte:head>

<div class="mx-auto flex max-w-4xl flex-col gap-6 py-8">
	<header class="flex flex-wrap items-start justify-between gap-4">
		<div>
			<h1 class="text-2xl font-semibold tracking-tight">Custom Fields</h1>
			<p class="mt-1 text-sm text-muted-foreground">Group related fields for editors to fill in on posts and pages.</p>
		</div>
		{#if isOwner}
			<Button variant="primary" onclick={() => edit()} disabled={loading || !!loadError}>
				<Icon name="plus" /> Create field group
			</Button>
		{/if}
	</header>

	{#if isOwner}
		<section aria-label="Field groups" class="overflow-hidden rounded-xl border border-border bg-card">
			{#if loading}
				<p role="status" class="p-5 text-sm text-muted-foreground">Loading groups…</p>
			{:else if loadError}
				<div class="flex items-center justify-between gap-3 p-5">
					<p role="alert" class="text-sm text-destructive">{loadError}</p>
					<Button size="sm" onclick={loadGroups}>Try again</Button>
				</div>
			{:else if groups.length}
				<ul class="divide-y divide-border">
					{#each groups as group (group.id)}
						<li class="flex items-start justify-between gap-3 p-4">
							<div class="min-w-0">
								<h2 class="break-words font-medium">{group.name}</h2>
								<p class="mt-1 text-xs text-muted-foreground">{contentTypeLabels[group.kind]} · {group.fields.length} {group.fields.length === 1 ? 'field' : 'fields'}</p>
								<p class="mt-2 truncate text-xs text-muted-foreground">{group.fields.map(field => field.label).join(', ')}</p>
							</div>
							<Button size="sm" variant="outline" onclick={() => edit(group)}>Edit</Button>
						</li>
					{/each}
				</ul>
			{:else}
				<div class="flex flex-col items-center px-6 py-14 text-center">
					<span class="mb-3 grid size-10 place-items-center rounded-xl border bg-background"><Icon name="form" class="size-5" /></span>
					<h2 class="text-sm font-medium">No field groups yet</h2>
					<p class="mt-1 max-w-xs text-sm text-muted-foreground">Create a group for details like a product price, an event date or a cover image.</p>
				</div>
			{/if}
		</section>
		{#if saved}<p role="status" class="text-sm text-muted-foreground">Field group saved.</p>{/if}

		<SettingsDialog {open} wide busy={saving} protect={mediaPicker.open} onClose={() => open = false}
			title={id ? 'Edit field group' : 'Create field group'}
			description={id ? 'Existing field keys and types are locked to preserve saved content.' : 'Choose where these fields appear and what editors can enter.'}>
			<form class="flex min-h-0 flex-col" onsubmit={save} inert={mediaPicker.open}>
				<div class="min-h-0 overflow-y-auto overscroll-contain p-5">
					<fieldset disabled={saving} class="min-w-0 space-y-5">
						<div class="grid gap-4 sm:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]">
							<div class="space-y-1.5">
								<Label for="custom-field-group-name">Group name</Label>
								<Input id="custom-field-group-name" class={control} bind:value={name} placeholder="e.g. Landing page hero" required maxlength={100} />
							</div>
							<div class="space-y-1.5">
								<Label for="custom-field-group-kind">Content type</Label>
								<Select id="custom-field-group-kind" label="Content type" value={kind} items={scopeOptions}
									triggerClass={selectControl} disabled={saving || scopeOptions.length === 1}
									onValueChange={(value) => { kind = value as CustomFieldGroupKind; }} />
							</div>
						</div>

						<div class="space-y-2.5">
							<h3 class="text-[13px] font-semibold text-foreground">Fields</h3>
							<FieldDefinitions bind:fields={rows} previous={savedGroup?.fields} {groups} groupId={id} {saving} />
						</div>
					</fieldset>
				</div>
				<footer class="shrink-0 space-y-3 border-t border-border px-5 py-3">
					{#if error}<p role="alert" class="max-h-20 overflow-y-auto break-words text-sm text-destructive">{error}</p>{/if}
					<div class="flex justify-end gap-2">
						<Button variant="outline" disabled={saving} onclick={() => open = false}>Cancel</Button>
						<Button type="submit" variant="primary" disabled={saving || !rows.length}>{saving ? 'Saving…' : 'Save group'}</Button>
					</div>
				</footer>
			</form>
			<MediaPicker />
		</SettingsDialog>
	{:else}
		<p class="text-sm text-muted-foreground">Ask an owner to manage custom field groups.</p>
	{/if}
</div>
