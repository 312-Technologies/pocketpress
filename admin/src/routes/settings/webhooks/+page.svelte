<script lang="ts">
	import { onDestroy } from 'svelte';
	import Icon from '$lib/components/ui/icon/Icon.svelte';
	import { DropdownMenu } from 'bits-ui';
	import WebhookDialog from './WebhookDialog.svelte';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import WebhookDeliveries from '$lib/components/webhooks/WebhookDeliveries.svelte';
	import { auth } from '$lib/auth.svelte';
	import {
		ApiError,
		listCategories,
		listTags,
		listWebhooks,
		testWebhook,
		updateWebhook,
		type Category,
		type Tag,
		type Webhook
	} from '$lib/api';

	type LoadState = 'pending' | 'success' | 'error';

	const isOwner = $derived(auth.user?.role === 'owner');

	let dialog = $state<WebhookDialog>();
	const menuClass = 'cursor-pointer rounded-sm px-2 py-1.5 text-[13px] outline-none data-[highlighted]:bg-accent';

	let webhooks = $state<Webhook[]>([]);
	let loadState = $state<LoadState>('pending');
	let loadError = $state('');
	let taxonomyState = $state<LoadState>('pending');
	let categories = $state<Category[]>([]);
	let tags = $state<Tag[]>([]);
	const categoryNames = $derived(new Map(categories.map((category) => [category.id, category.name])));
	const tagNames = $derived(new Map(tags.map((tag) => [tag.id, tag.name])));

	let rowBusy = $state<Record<string, boolean>>({});
	let rowError = $state<Record<string, string>>({});
	let testBusy = $state<Record<string, boolean>>({});
	let testMessage = $state<Record<string, string>>({});
	let testError = $state<Record<string, string>>({});
	let expandedDeliveries = $state<Record<string, boolean>>({});
	let deliveriesRefreshToken = $state<Record<string, number>>({});

	// setTimeout ids for the "refresh deliveries once more ~2s after a test
	// send" behavior — plain object (not reactive state), cleared on destroy.
	const testTimers: Record<string, ReturnType<typeof setTimeout>> = {};
	onDestroy(() => {
		for (const timer of Object.values(testTimers)) clearTimeout(timer);
	});

	function describeError(err: unknown): string {
		if (err instanceof ApiError) return err.message;
		return err instanceof Error ? err.message : 'Something went wrong.';
	}

	async function loadWebhooks() {
		loadState = 'pending';
		try {
			const { webhooks: fetched } = await listWebhooks();
			webhooks = fetched;
			loadState = 'success';
		} catch (err) {
			loadError = err instanceof Error ? err.message : 'Unable to load webhooks.';
			loadState = 'error';
		}
	}

	async function loadTaxonomy() {
		taxonomyState = 'pending';
		try {
			const [categoryResult, tagResult] = await Promise.all([listCategories(), listTags()]);
			categories = categoryResult.categories;
			tags = tagResult.tags;
			taxonomyState = 'success';
		} catch {
			taxonomyState = 'error';
		}
	}

	$effect(() => {
		if (isOwner) {
			loadWebhooks();
			loadTaxonomy();
		}
	});

	function saveRow(webhook: Webhook) {
		webhooks = webhooks.some(item => item.id === webhook.id)
			? webhooks.map(item => item.id === webhook.id ? webhook : item)
			: [...webhooks, webhook];
		rowError[webhook.id] = '';
	}

	async function toggleActive(webhook: Webhook) {
		rowError = { ...rowError, [webhook.id]: '' };
		rowBusy = { ...rowBusy, [webhook.id]: true };
		try {
			const { webhook: updated } = await updateWebhook(webhook.id, { active: !webhook.active });
			saveRow(updated);
		} catch (err) {
			rowError = { ...rowError, [webhook.id]: describeError(err) };
		} finally {
			rowBusy = { ...rowBusy, [webhook.id]: false };
		}
	}

	function toggleDeliveries(id: string) {
		expandedDeliveries = { ...expandedDeliveries, [id]: !expandedDeliveries[id] };
	}

	function bumpDeliveries(id: string) {
		deliveriesRefreshToken = { ...deliveriesRefreshToken, [id]: (deliveriesRefreshToken[id] ?? 0) + 1 };
	}

	async function handleTest(webhook: Webhook) {
		testMessage[webhook.id] = '';
		testError = { ...testError, [webhook.id]: '' };
		testBusy = { ...testBusy, [webhook.id]: true };
		try {
			await testWebhook(webhook.id);
			testMessage = { ...testMessage, [webhook.id]: 'Test delivery queued' };
			expandedDeliveries = { ...expandedDeliveries, [webhook.id]: true };
			clearTimeout(testTimers[webhook.id]);
			// The delivery is processed asynchronously by the backend worker — give
			// it a couple of seconds, then refresh the (already open) deliveries
			// panel once so the new attempt shows up without a manual reload.
			testTimers[webhook.id] = setTimeout(() => {
				bumpDeliveries(webhook.id);
			}, 2000);
		} catch (err) {
			testError = { ...testError, [webhook.id]: describeError(err) };
		} finally {
			testBusy = { ...testBusy, [webhook.id]: false };
		}
	}
</script>

<svelte:head><title>Webhooks</title></svelte:head>

<div class="mx-auto flex max-w-4xl flex-col gap-6 py-8">
	<header class="flex flex-wrap items-start justify-between gap-4">
		<div>
			<h1 class="text-2xl font-semibold tracking-tight">Webhooks</h1>
			<p class="mt-1 text-sm text-muted-foreground">Notify your website or integrations when posts and pages change.</p>
		</div>
		{#if isOwner}
			<Button variant="primary" disabled={loadState !== 'success'} onclick={() => dialog?.show({ mode: 'create' })}>
				<Icon name="plus" /> Create webhook
			</Button>
		{/if}
	</header>

	{#if !isOwner}
		<p class="text-sm text-muted-foreground">You don't have access to this page. Ask an owner for access.</p>
	{:else}
		<section aria-label="Existing webhooks" class="overflow-hidden rounded-xl border border-border bg-card">
			{#if loadState === 'pending'}
				<p class="p-5 text-sm text-muted-foreground" role="status">Loading webhooks…</p>
			{:else if loadState === 'error'}
				<div class="flex items-center justify-between gap-3 p-5">
					<p class="text-sm text-destructive" role="alert">{loadError}</p>
					<Button size="sm" onclick={loadWebhooks}>Try again</Button>
				</div>
			{:else if !webhooks.length}
				<div class="flex flex-col items-center px-6 py-14 text-center">
					<span class="mb-3 grid size-10 place-items-center rounded-xl border bg-background"><Icon name="link" class="size-5" /></span>
					<h2 class="text-sm font-medium">No webhooks yet</h2>
					<p class="mt-1 max-w-xs text-sm text-muted-foreground">Create a webhook to refresh your site when you publish a post.</p>
				</div>
			{:else}
				<ul class="divide-y divide-border">
					{#each webhooks as webhook (webhook.id)}
						{@const id = webhook.id}
						<li class="space-y-3 p-4">
							<div class="flex flex-wrap items-start justify-between gap-3">
								<div class="min-w-0 flex-1 basis-64">
									<div class="flex flex-wrap items-center gap-2">
										<span class="break-all font-medium">{webhook.name}</span>
										<Badge variant={webhook.active ? 'outline' : 'secondary'}>{webhook.active ? 'Active' : 'Paused'}</Badge>
									</div>
									<p class="mt-1 break-all text-xs text-muted-foreground">{webhook.url}</p>
									<details class="mt-2 text-xs text-muted-foreground">
										<summary class="w-fit cursor-pointer hover:text-foreground">
											{webhook.events.length} {webhook.events.length === 1 ? 'event' : 'events'}
											{#if webhook.category_ids.length || webhook.tag_ids.length} · Filtered{/if}
										</summary>
										<div class="mt-2 flex flex-wrap gap-1.5">
											{#each webhook.events as evt (evt)}
												<Badge variant="outline">{evt}</Badge>
											{/each}
											{#each webhook.category_ids as category (category)}
												<Badge variant="secondary">Category: {categoryNames.get(category) ?? (taxonomyState === 'success' ? 'Deleted category' : category)}</Badge>
											{/each}
											{#each webhook.tag_ids as tag (tag)}
												<Badge variant="secondary">Tag: {tagNames.get(tag) ?? (taxonomyState === 'success' ? 'Deleted tag' : tag)}</Badge>
											{/each}
										</div>
									</details>
								</div>
								<div class="flex flex-wrap items-center gap-2">
									<Button size="sm" variant="outline" disabled={rowBusy[id]} onclick={() => dialog?.show({ mode: 'edit', webhook })}>Edit</Button>
									<Button size="sm" variant="outline" disabled={testBusy[id] || rowBusy[id]} onclick={() => handleTest(webhook)}>
										{testBusy[id] ? 'Sending…' : 'Send test'}
									</Button>
									<Button size="sm" variant="ghost" aria-expanded={!!expandedDeliveries[id]} onclick={() => toggleDeliveries(id)}>
										{expandedDeliveries[id] ? 'Hide deliveries' : 'View deliveries'}
									</Button>
									<DropdownMenu.Root>
										<DropdownMenu.Trigger aria-label={'Actions for ' + webhook.name} disabled={rowBusy[id] || testBusy[id]}
											class="grid size-8 place-items-center rounded-button text-muted-foreground hover:bg-accent hover:text-foreground">
											<Icon name="moreHoriz" />
										</DropdownMenu.Trigger>
										<DropdownMenu.Portal>
											<DropdownMenu.Content sideOffset={4} align="end" class="z-50 min-w-40 rounded-md border border-border bg-popover p-1 text-popover-foreground shadow-md">
												<DropdownMenu.Item class={menuClass} onSelect={() => toggleActive(webhook)}>{webhook.active ? 'Pause' : 'Activate'}</DropdownMenu.Item>
												<DropdownMenu.Item class={menuClass} onSelect={() => dialog?.show({ mode: 'rotate', webhook })}>Rotate secret</DropdownMenu.Item>
												<DropdownMenu.Item class={menuClass + ' text-destructive'} onSelect={() => dialog?.show({ mode: 'delete', webhook })}>Delete</DropdownMenu.Item>
											</DropdownMenu.Content>
										</DropdownMenu.Portal>
									</DropdownMenu.Root>
								</div>
							</div>
							{#if testMessage[id]}<p class="text-xs text-muted-foreground" role="status">{testMessage[id]}</p>{/if}
							{#if testError[id]}<p class="text-xs text-destructive" role="alert">{testError[id]}</p>{/if}
							{#if rowError[id]}<p class="text-xs text-destructive" role="alert">{rowError[id]}</p>{/if}
							{#if expandedDeliveries[id]}
								<WebhookDeliveries webhookId={id} refreshToken={deliveriesRefreshToken[id] ?? 0} />
							{/if}
						</li>
					{/each}
				</ul>
			{/if}
		</section>

		<details class="text-sm text-muted-foreground">
			<summary class="w-fit cursor-pointer hover:text-foreground">Verifying signatures</summary>
			<div class="mt-3 space-y-2 text-xs leading-relaxed">
				<p>Each request includes X-PocketPress-Event, X-PocketPress-Delivery, X-PocketPress-Timestamp and X-PocketPress-Signature.</p>
				<p>Use the timestamp header and the raw request body to calculate the signature.</p>
				<code class="block overflow-x-auto rounded-md border bg-card p-3">HMAC-SHA256(secret, timestamp + "." + raw_request_body)</code>
				<p>Compare the hex digest to the value after <code>sha256=</code> in X-PocketPress-Signature using a constant-time comparison.</p>
			</div>
		</details>
		<WebhookDialog bind:this={dialog} {categories} {tags} {taxonomyState} retry={loadTaxonomy}
			onSave={saveRow} onDelete={id => webhooks = webhooks.filter(item => item.id !== id)} />
	{/if}
</div>
