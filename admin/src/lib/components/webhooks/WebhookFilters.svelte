<script lang="ts">
	import Checkbox from '$lib/components/ui/checkbox/checkbox.svelte';

	type Term = { id: string; name: string };
	let {
		categories,
		tags,
		categoryIds = $bindable(),
		tagIds = $bindable(),
		errors,
		disabled = false
	}: {
		categories: Term[];
		tags: Term[];
		categoryIds: string[];
		tagIds: string[];
		errors: Record<string, string>;
		disabled?: boolean;
	} = $props();
</script>

{#snippet termGroup(
	label: string,
	terms: Term[],
	selected: string[],
	setSelected: (ids: string[]) => void,
	error: string | undefined
)}
	{@const missing = selected.filter((id) => !terms.some((term) => term.id === id))}
	<fieldset class="min-w-0 space-y-2 rounded-md border border-border p-2" {disabled}>
		<legend class="px-1 text-sm font-medium text-foreground">{label}</legend>
		<div class="max-h-36 space-y-1.5 overflow-y-auto">
			{#if terms.length === 0 && missing.length === 0}
				<p class="text-xs text-muted-foreground">No {label.toLowerCase()} yet.</p>
			{/if}
			{#each terms as term (term.id)}
				<label class="flex items-center gap-2 text-sm text-foreground">
					<Checkbox
						{disabled}
						checked={selected.includes(term.id)}
						onCheckedChange={(checked) => setSelected(checked
							? [...selected, term.id]
							: selected.filter((id) => id !== term.id))}
					/>
					{term.name}
				</label>
			{/each}
			{#each missing as id (id)}
				<label class="flex items-center gap-2 text-xs text-muted-foreground">
					<Checkbox {disabled} checked onCheckedChange={() => setSelected(selected.filter((item) => item !== id))} />
					Deleted term ({id})
				</label>
			{/each}
		</div>
		{#if error}
			<p class="text-xs text-destructive" role="alert">{error}</p>
		{/if}
	</fieldset>
{/snippet}

<div class="mt-2 space-y-2">
	<p class="text-xs text-muted-foreground">Match any term in each group with a selection. Leave both groups empty to match all posts.</p>
	<div class="grid gap-3 sm:grid-cols-2">
		{@render termGroup('Categories', categories, categoryIds, (ids) => (categoryIds = ids), errors.category_ids)}
		{@render termGroup('Tags', tags, tagIds, (ids) => (tagIds = ids), errors.tag_ids)}
	</div>
</div>
