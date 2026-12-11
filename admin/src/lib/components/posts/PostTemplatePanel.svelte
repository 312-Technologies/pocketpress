<script lang="ts">
	import { goto } from '$app/navigation';
	import { createPostFromTemplate, createTemplate, listTemplates, type PostKind, type PostTemplate, type TemplateCreatePayload } from '$lib/api';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';

	let { kind = 'post', title, canStart, disabled, snapshot }: {
		kind?: PostKind;
		title: string;
		canStart: boolean;
		disabled: boolean;
		snapshot: () => Omit<TemplateCreatePayload, 'name'>;
	} = $props();

	let mode = $state<'save' | 'use' | null>(null);
	let name = $state('');
	let templates = $state<PostTemplate[]>([]);
	let templateId = $state('');
	let busy = $state(false);
	let error = $state('');
	let notice = $state('');

	function openSave() {
		name = title.trim().slice(0, 100);
		error = notice = '';
		mode = 'save';
	}

	async function openUse() {
		mode = 'use';
		busy = true;
		error = notice = templateId = '';
		try {
			templates = (await listTemplates(kind)).templates;
		} catch (err) {
			error = err instanceof Error ? err.message : 'Unable to load templates.';
		} finally { busy = false; }
	}

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		if (busy || disabled) return;
		busy = true;
		error = '';
		try {
			if (mode === 'save') {
				const result = await createTemplate({ ...snapshot(), name: name.trim() });
				notice = `Saved “${result.template.name}” to Templates.`;
			} else if (mode === 'use' && canStart && templateId) {
				const { post } = await createPostFromTemplate(templateId);
				await goto((kind === 'page' ? '/pages/' : '/posts/') + post.id);
			}
			mode = null;
		} catch (err) {
			error = err instanceof Error ? err.message : 'Unable to complete the template action.';
		} finally { busy = false; }
	}
</script>

<section aria-label={kind === 'page' ? 'Page template' : 'Post template'} class="space-y-2 rounded-lg border border-border bg-card px-3.5 py-3">
	<div class="flex items-center justify-between gap-2">
		<h2 class="text-[13px] font-semibold">Template</h2>
		<a href="/templates" class="text-xs text-muted-foreground underline-offset-2 hover:underline">View templates</a>
	</div>
	{#if !mode}
		<div class="flex flex-wrap gap-2">
			{#if canStart}<Button size="sm" variant="outline" {disabled} onclick={openUse}>Start from template</Button>{/if}
			<Button size="sm" variant="outline" {disabled} onclick={openSave}>Save as template</Button>
		</div>
	{:else}
		<form class="space-y-2" onsubmit={submit}>
			{#if mode === 'save'}
				<label class="grid gap-1 text-xs">Template name<Input bind:value={name} maxlength={100} required placeholder="e.g. Product review" /></label>
				<p class="text-xs text-muted-foreground">Reuse this title, body, cover and publishing details in future drafts.</p>
			{:else if busy && !templateId}
				<p class="text-xs" role="status">Loading templates…</p>
			{:else if templates.length}
				<label class="grid gap-1 text-xs">Choose a template
					<select bind:value={templateId} class="min-w-0 rounded-md border border-control-border bg-control p-2 text-sm" required>
						<option value="" disabled>Select template</option>
						{#each templates as template (template.id)}<option value={template.id}>{template.name}</option>{/each}
					</select>
				</label>
			{:else if !error}
				<p class="text-xs text-muted-foreground">No {kind} templates yet. <a class="underline" href="/templates">Create a template</a></p>
			{/if}
			<div class="flex gap-2">
				{#if mode === 'save' || templateId}
					<Button type="submit" size="sm" variant="primary" disabled={busy || disabled || (mode === 'save' ? !name.trim() : !canStart)}>{mode === 'save' ? 'Save template' : 'Create draft'}</Button>
				{/if}
				<Button type="button" size="sm" variant="ghost" disabled={busy} onclick={() => { mode = null; error = ''; }}>Cancel</Button>
			</div>
		</form>
	{/if}
	{#if error}<p role="alert" class="text-xs text-destructive">{error}</p>{/if}
	{#if notice}<p role="status" class="text-xs text-muted-foreground">{notice}</p>{/if}
</section>
