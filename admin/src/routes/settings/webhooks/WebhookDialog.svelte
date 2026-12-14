<script lang="ts">
	import { tick } from 'svelte';
	import SettingsDialog from '$lib/components/settings/SettingsDialog.svelte';
	import WebhookFilters from '$lib/components/webhooks/WebhookFilters.svelte';
	import Icon from '$lib/components/ui/icon/Icon.svelte';
	import Checkbox from '$lib/components/ui/checkbox/checkbox.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import {
		ApiError, createWebhook, updateWebhook, deleteWebhook, rotateWebhookSecret,
		type Category, type Tag, type Webhook, type WebhookEvent
	} from '$lib/api';

	let { categories, tags, taxonomyState, retry, onSave, onDelete }: {
		categories: Category[];
		tags: Tag[];
		taxonomyState: 'pending' | 'success' | 'error';
		retry: () => void;
		onSave: (webhook: Webhook) => void;
		onDelete: (id: string) => void;
	} = $props();

	const actions = ['published', 'updated', 'unpublished', 'deleted'] as const;
	type Action = { mode: 'create' } | { mode: 'edit' | 'delete' | 'rotate'; webhook: Webhook };
	let action = $state<Action | null>(null);
	let name = $state('');
	let url = $state('');
	let events = $state<WebhookEvent[]>([]);
	let categoryIds = $state<string[]>([]);
	let tagIds = $state<string[]>([]);
	let active = $state(true);
	let filtersOpen = $state(false);
	let saving = $state(false);
	let error = $state('');
	let fields = $state<Record<string, string>>({});
	// Only the reveal step holds the secret. Never pass it to the list.
	let secret = $state('');
	let copyState = $state<'idle' | 'copied' | 'failed'>('idle');
	let copyButton = $state<HTMLButtonElement | null>(null);

	export function show(next: Action) {
		const webhook = next.mode === 'create' ? null : next.webhook;
		name = webhook?.name ?? '';
		url = webhook?.url ?? '';
		events = [...(webhook?.events ?? [])];
		categoryIds = [...(webhook?.category_ids ?? [])];
		tagIds = [...(webhook?.tag_ids ?? [])];
		active = webhook?.active ?? true;
		filtersOpen = !!(categoryIds.length || tagIds.length);
		fields = {};
		error = '';
		copyState = 'idle';
		action = next;
	}

	function close() {
		secret = '';
		action = null;
	}

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		if (!action || saving || secret) return;
		saving = true;
		error = '';
		fields = {};
		try {
			const payload = { name, url, events, category_ids: categoryIds, tag_ids: tagIds, active };
			if (action.mode === 'delete') {
				const id = action.webhook.id;
				await deleteWebhook(id);
				onDelete(id);
				close();
			} else if (action.mode === 'edit') {
				const { webhook } = await updateWebhook(action.webhook.id, payload);
				onSave(webhook);
				close();
			} else {
				if (action.mode === 'rotate') {
					secret = (await rotateWebhookSecret(action.webhook.id)).secret;
				} else {
					const result = await createWebhook(payload);
					secret = result.secret;
					name = result.webhook.name;
					onSave(result.webhook);
				}
				await tick();
				copyButton?.focus();
			}
		} catch (err) {
			if (err instanceof ApiError && err.code === 'validation_failed') {
				fields = err.details ?? {};
				if (fields.category_ids || fields.tag_ids) filtersOpen = true;
			}
			error = err instanceof Error ? err.message : 'Something went wrong. Try again.';
		} finally {
			saving = false;
		}
	}

	async function copySecret() {
		const current = action;
		try {
			await navigator.clipboard.writeText(secret);
			if (action === current) copyState = 'copied';
		} catch {
			if (action === current) copyState = 'failed';
		}
	}

	const mode = $derived(action?.mode ?? 'create');
	const confirming = $derived(mode === 'delete' || mode === 'rotate');
	const titles = { create: 'Create webhook', edit: 'Edit webhook', delete: 'Delete webhook?', rotate: 'Rotate secret?' };
	const descriptions = $derived({
		create: 'Choose which events PocketPress sends to your endpoint.',
		edit: 'Update the endpoint, events and filters for this webhook.',
		delete: 'Delete “' + name + '” and stop sending events to this endpoint? This cannot be undone.',
		rotate: 'The old secret stops working immediately. Update “' + name + '” with the new secret after rotation.'
	});
	const submitLabels = { create: 'Create webhook', edit: 'Save', delete: 'Confirm delete', rotate: 'Confirm rotate' };
</script>

<SettingsDialog open={!!action} onClose={close} busy={saving} protect={!!secret}
	title={secret ? 'Copy your webhook secret' : titles[mode]}
	description={secret ? 'The signing secret for “' + name + '” is shown only once. Store it somewhere secure.' : descriptions[mode]}>
	{#if secret}
		<div class="space-y-4 overflow-auto p-5">
			<code class="block cursor-text select-all break-all rounded-lg border bg-background p-3 text-sm">{secret}</code>
			{#if copyState === 'failed'}
				<p role="alert" class="text-xs text-destructive">Unable to copy. Select the secret above and copy it manually.</p>
			{/if}
			<div class="flex justify-end gap-2">
				<Button variant="outline" onclick={close}>Done</Button>
				<Button variant="primary" bind:ref={copyButton} onclick={copySecret} aria-live="polite">
					<Icon name={copyState === 'copied' ? 'check' : 'copy'} /> {copyState === 'copied' ? 'Copied' : 'Copy secret'}
				</Button>
			</div>
		</div>
	{:else}
		<form class="flex min-h-0 flex-col" onsubmit={submit} novalidate>
			{#if !confirming}
				<div class="min-h-0 overflow-y-auto overscroll-contain p-5">
					<fieldset disabled={saving} class="min-w-0 space-y-4">
						<div class="space-y-1.5">
							<Label for="webhook-name">Name</Label>
							<Input id="webhook-name" bind:value={name} placeholder="Production website" required
								aria-invalid={!!fields.name} aria-describedby={fields.name ? 'webhook-name-error' : undefined} />
							{#if fields.name}<p id="webhook-name-error" class="text-xs text-destructive">{fields.name}</p>{/if}
						</div>
						<div class="space-y-1.5">
							<Label for="webhook-url">URL</Label>
							<Input id="webhook-url" type="url" bind:value={url} placeholder="https://example.com/api/webhook" required
								aria-invalid={!!fields.url} aria-describedby={fields.url ? 'webhook-url-error' : undefined} />
							{#if fields.url}<p id="webhook-url-error" class="text-xs text-destructive">{fields.url}</p>{/if}
						</div>
						<fieldset class="min-w-0 space-y-2">
							<legend class="text-sm font-medium">Events</legend>
							<div class="grid gap-2.5 rounded-lg border p-3 min-[410px]:grid-cols-2">
								{#each ['post', 'page'] as kind}
									<div class="space-y-2.5">
										{#each actions as verb}
											{@const value = (kind + '.' + verb) as WebhookEvent}
											<label class="flex cursor-pointer items-center gap-2 text-[13px]">
												<Checkbox checked={events.includes(value)} onCheckedChange={checked => events = checked ? [...events, value] : events.filter(e => e !== value)} />
												{kind === 'post' ? 'Post' : 'Page'} {verb}
											</label>
										{/each}
									</div>
								{/each}
							</div>
							{#if fields.events}<p class="text-xs text-destructive">{fields.events}</p>{/if}
						</fieldset>
						{#if taxonomyState === 'success'}
							<details bind:open={filtersOpen} class="group/filters">
								<summary class="flex cursor-pointer list-none items-center gap-1.5 text-sm font-medium">
									<Icon name="navArrowRight" class="size-3.5 group-open/filters:rotate-90" /> Post filters
									<span class="ml-auto text-xs font-normal text-muted-foreground">{categoryIds.length || tagIds.length ? (categoryIds.length + tagIds.length) + ' selected' : 'All posts'}</span>
								</summary>
								<WebhookFilters {categories} {tags} bind:categoryIds bind:tagIds errors={fields} disabled={saving} />
							</details>
						{:else if taxonomyState === 'error'}
							<div role="status" class="flex items-center justify-between gap-2 text-xs text-muted-foreground">
								Unable to load categories and tags.
								<Button size="sm" onclick={retry}>Retry</Button>
							</div>
						{:else}
							<p role="status" class="text-xs text-muted-foreground">Loading post filters…</p>
						{/if}
						<label class="flex cursor-pointer items-center gap-2 text-sm"><Checkbox bind:checked={active} /> Active</label>
					</fieldset>
				</div>
			{/if}
			<footer class="shrink-0 space-y-3 px-5 py-4" class:border-t={!confirming}>
				{#if error}<p role="alert" class="text-sm text-destructive">{error}</p>{/if}
				<div class="flex justify-end gap-2">
					<Button variant="outline" onclick={close} disabled={saving}>Cancel</Button>
					<Button type="submit" variant={confirming ? 'destructive' : 'primary'} disabled={saving}>
						{saving ? 'Saving…' : submitLabels[mode]}
					</Button>
				</div>
			</footer>
		</form>
	{/if}
</SettingsDialog>
