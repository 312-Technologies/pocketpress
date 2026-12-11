<script lang="ts">
	import { onMount } from 'svelte';
	import { listCategories, listCustomFieldGroups, type Category, type CustomFieldDefinition, type CustomFieldGroup } from '$lib/api';
	import FieldDefinitions from '$lib/components/posts/FieldDefinitions.svelte';
	let { fields = $bindable([]), categoryIds = $bindable([]), existing, saving = false }: {
		fields: CustomFieldDefinition[]; categoryIds: string[]; existing?: CustomFieldGroup; saving?: boolean;
	} = $props();
	let categories = $state<Category[]>([]);
	let groups = $state<CustomFieldGroup[]>([]);
	let error = $state('');
	async function load() {
		error = '';
		try {
			const [c, g] = await Promise.all([listCategories(), listCustomFieldGroups('post')]);
			categories = c.categories ?? [];
			groups = g.groups ?? [];
		} catch { error = 'Unable to load categories and field groups.'; }
	}
	onMount(() => { void load(); });
</script>

<fieldset class="min-w-0 space-y-3 rounded-lg border border-border p-3" disabled={saving}>
	<legend class="px-1 text-sm font-medium">Custom fields</legend>
	<FieldDefinitions bind:fields previous={existing?.fields} {groups} groupId={existing?.id} {saving} />
</fieldset>
<fieldset class="min-w-0 space-y-2" disabled={saving}>
	<legend class="text-sm font-medium">Apply automatically in categories</legend>
	{#if error}<p role="alert" class="text-xs text-destructive">{error} <button type="button" class="underline" onclick={load}>Retry</button></p>
	{:else if categories.length}
		<div class="flex flex-wrap gap-2">
			{#each categories as category (category.id)}
				<label class="inline-flex items-center gap-2 rounded-md border border-border px-2 py-1 text-sm">
					<input type="checkbox" value={category.id} bind:group={categoryIds} />{category.name}
				</label>
			{/each}
		</div>
	{:else}<a href="/categories" class="text-xs underline">Manage categories</a>{/if}
</fieldset>
