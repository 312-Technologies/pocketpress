<script lang="ts">
	import CreateKeyDialog from './CreateKeyDialog.svelte';
	import Icon from '$lib/components/ui/icon/Icon.svelte';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { auth } from '$lib/auth.svelte';
	import {
		ApiError,
		deleteAPIKey,
		listAPIKeys,
		revokeAPIKey,
		type APIKey,
		type APIKeyPermission
	} from '$lib/api';

	type LoadState = 'pending' | 'success' | 'error';

	const isOwner = $derived(auth.user?.role === 'owner');

	let permissions = $state<APIKeyPermission[]>([]);
	let keys = $state<APIKey[]>([]);
	let loadState = $state<LoadState>('pending');
	let loadError = $state('');

	let rowBusy = $state<Record<string, boolean>>({});
	let rowError = $state<Record<string, string>>({});
	let confirmRevokeId = $state<string | null>(null);
	let confirmDeleteId = $state<string | null>(null);

	function describeError(err: unknown): string {
		if (err instanceof ApiError) return err.message;
		return err instanceof Error ? err.message : 'Something went wrong.';
	}

	async function loadKeys() {
		loadState = 'pending';
		try {
			const { api_keys, permissions: catalog } = await listAPIKeys();
			permissions = catalog ?? [];
			keys = api_keys;
			loadState = 'success';
		} catch (err) {
			loadError = err instanceof Error ? err.message : 'Unable to load API keys.';
			loadState = 'error';
		}
	}

	$effect(() => {
		if (isOwner) loadKeys();
	});

	async function handleRevoke(id: string) {
		rowBusy = { ...rowBusy, [id]: true };
		rowError = { ...rowError, [id]: '' };
		try {
			const { api_key } = await revokeAPIKey(id);
			keys = keys.map((k) => (k.id === id ? api_key : k));
			confirmRevokeId = null;
		} catch (err) {
			rowError = { ...rowError, [id]: describeError(err) };
		} finally {
			rowBusy = { ...rowBusy, [id]: false };
		}
	}

	async function handleDelete(id: string) {
		rowBusy = { ...rowBusy, [id]: true };
		rowError = { ...rowError, [id]: '' };
		try {
			await deleteAPIKey(id);
			keys = keys.filter((k) => k.id !== id);
			confirmDeleteId = null;
		} catch (err) {
			rowError = { ...rowError, [id]: describeError(err) };
		} finally {
			rowBusy = { ...rowBusy, [id]: false };
		}
	}

	function formatWhen(iso: string | null): string {
		if (!iso) return '—';
		try {
			return new Date(iso).toLocaleString();
		} catch {
			return iso;
		}
	}
</script>

{#if !isOwner}
	<div class="mx-auto max-w-2xl py-16 text-center">
		<h1 class="text-xl font-semibold">API keys</h1>
		<p class="mt-2 text-muted-foreground">Only the site owner can manage API keys.</p>
	</div>
{:else}
	<div class="mx-auto flex max-w-4xl flex-col gap-6 py-8">
		<header class="flex flex-wrap items-start justify-between gap-4">
			<div>
				<h1 class="text-2xl font-semibold tracking-tight">API keys</h1>
				<p class="mt-1 text-sm text-muted-foreground">
					Manage access to your PocketPress API.
					<a class="underline underline-offset-4" href="https://pocketpress.312.sh/docs/#publishing" target="_blank" rel="noreferrer">View docs</a>
				</p>
			</div>
			<CreateKeyDialog {permissions} disabled={loadState !== 'success'} onCreate={key => keys = [...keys, key]} />
		</header>

		<section aria-label="Existing keys" class="overflow-hidden rounded-xl border border-border bg-card">
			{#if loadState === 'pending'}
				<p class="p-5 text-sm text-muted-foreground" role="status">Loading keys…</p>
			{:else if loadState === 'error'}
				<div class="flex items-center justify-between gap-3 p-5">
					<p class="text-sm text-destructive" role="alert">{loadError}</p>
					<Button size="sm" onclick={loadKeys}>Try again</Button>
				</div>
			{:else if keys.length === 0}
				<div class="flex flex-col items-center px-6 py-14 text-center">
					<span class="mb-3 grid size-10 place-items-center rounded-xl border bg-background"><Icon name="key" class="size-5" /></span>
					<h2 class="text-sm font-medium">No API keys yet</h2>
					<p class="mt-1 max-w-xs text-sm text-muted-foreground">Create a key to connect your website or automate publishing.</p>
				</div>
			{:else}
				<ul class="divide-y divide-border">
					{#each keys as key (key.id)}
						<li class="p-4">
							<div class="flex flex-wrap items-start justify-between gap-3">
								<div class="min-w-0 flex-1 basis-64">
									<div class="flex flex-wrap items-center gap-2">
										<span class="break-all font-medium">{key.name}</span>
										<code class="text-xs text-muted-foreground">{key.prefix}…</code>
										{#if key.revoked_at}
											<Badge variant="secondary">Revoked</Badge>
										{:else if key.expires_at && Date.parse(key.expires_at) <= Date.now()}
											<Badge variant="secondary">Expired</Badge>
										{/if}
									</div>
									<p class="mt-1 text-xs text-muted-foreground">
										Created {formatWhen(key.created_at)} · Last
										used {formatWhen(key.last_used_at)}
										{#if key.expires_at}
											· Expires {formatWhen(key.expires_at)}
										{/if}
									</p>
									<details class="mt-2 text-xs text-muted-foreground">
										<summary class="w-fit cursor-pointer hover:text-foreground">{key.scopes.length} {key.scopes.length === 1 ? 'permission' : 'permissions'}</summary>
										<p class="mt-1 break-words leading-relaxed">{key.scopes.join(', ')}</p>
									</details>
								</div>
								<div class="flex flex-wrap gap-2">
									{#if !key.revoked_at}
										{#if confirmRevokeId === key.id}
											<Button
												type="button"
												size="sm"
												variant="destructive"
												disabled={rowBusy[key.id]}
												onclick={() => handleRevoke(key.id)}>Confirm revoke</Button
											>
											<Button type="button" size="sm" variant="ghost" onclick={() => (confirmRevokeId = null)}
												>Cancel</Button
											>
										{:else}
											<Button
												type="button"
												size="sm"
												variant="outline"
												onclick={() => {
													confirmRevokeId = key.id;
													confirmDeleteId = null;
												}}>Revoke</Button
											>
										{/if}
									{/if}
									{#if confirmDeleteId === key.id}
										<Button
											type="button"
											size="sm"
											variant="destructive"
											disabled={rowBusy[key.id]}
											onclick={() => handleDelete(key.id)}>Confirm delete</Button
										>
										<Button type="button" size="sm" variant="ghost" onclick={() => (confirmDeleteId = null)}
											>Cancel</Button
										>
									{:else}
										<Button
											type="button"
											size="sm"
											variant="ghost"
											onclick={() => {
												confirmDeleteId = key.id;
												confirmRevokeId = null;
											}}>Delete</Button
										>
									{/if}
								</div>
							</div>
							{#if rowError[key.id]}
								<p class="mt-2 text-sm text-destructive">{rowError[key.id]}</p>
							{/if}
						</li>
					{/each}
				</ul>
			{/if}
		</section>
	</div>
{/if}
