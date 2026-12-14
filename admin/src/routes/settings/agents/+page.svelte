<script lang="ts">
	import { onMount } from 'svelte';
	import { listAgentKeys, revokeAgentKey, type AgentKey } from '$lib/api';
	import { auth } from '$lib/auth.svelte';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import Icon from '$lib/components/ui/icon/Icon.svelte';
	import SettingsDialog from '$lib/components/settings/SettingsDialog.svelte';
	import CreateCredentialDialog, { permissions } from './CreateCredentialDialog.svelte';

	let keys = $state<AgentKey[]>([]);
	let loading = $state(true);
	let loadError = $state('');
	let revokeError = $state('');
	let confirming = $state<AgentKey | null>(null);
	let revoking = $state(false);
	const isOwner = $derived(auth.user?.role === 'owner');

	onMount(() => {
		if (isOwner) void loadKeys();
	});

	async function loadKeys() {
		loading = true;
		loadError = '';
		try {
			keys = (await listAgentKeys()).keys;
		} catch (err) {
			loadError = err instanceof Error ? err.message : 'Unable to load credentials.';
		} finally {
			loading = false;
		}
	}

	async function revoke() {
		if (revoking || !confirming) return;
		const id = confirming.id;
		revoking = true;
		revokeError = '';
		try {
			await revokeAgentKey(id);
			keys = keys.map(item => item.id === id ? { ...item, revoked_at: new Date().toISOString() } : item);
			confirming = null;
		} catch (err) {
			revokeError = err instanceof Error ? err.message : 'Unable to revoke credential.';
		} finally {
			revoking = false;
		}
	}
</script>

<svelte:head><title>Agents</title></svelte:head>

<div class="mx-auto flex max-w-4xl flex-col gap-6 py-8">
	<header class="flex flex-wrap items-start justify-between gap-4">
		<div>
			<h1 class="text-2xl font-semibold tracking-tight">Agents</h1>
			<p class="mt-1 text-sm text-muted-foreground">Manage credentials for the Agent API and MCP clients.</p>
		</div>
		{#if isOwner}
			<CreateCredentialDialog disabled={loading || !!loadError} onCreate={key => keys = [key, ...keys]} />
		{/if}
	</header>

	{#if isOwner}
		<aside aria-labelledby="agent-access-title" class="flex gap-3 rounded-xl border border-border bg-muted/30 p-4 text-sm compact:p-3">
			<svg aria-hidden="true" class="mt-0.5 size-4 shrink-0 text-muted-foreground" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round">
				<circle cx="12" cy="12" r="9" />
				<path d="M12 11v5m0-9v.4" />
			</svg>
			<div class="min-w-0">
				<h2 id="agent-access-title" class="font-medium">Why do I need a credential?</h2>
				<p class="mt-1 leading-relaxed text-muted-foreground">
					MCP connects an assistant like Claude to PocketPress. The credential controls what it can do.
					With <strong class="font-medium text-foreground">Draft writer</strong>, Claude can prepare a post and share a preview, but it can’t publish.
				</p>
				<details class="mt-2">
					<summary class="w-fit cursor-pointer text-xs font-medium hover:underline focus-visible:outline-2 focus-visible:outline-ring">How to connect an MCP client</summary>
					<ol class="mt-2 list-decimal space-y-1.5 pl-4 text-[13px] leading-relaxed text-muted-foreground [overflow-wrap:anywhere]">
						<li>Create a credential for your assistant. Choose its permissions and copy the key when it appears.</li>
						<li>Install the PocketPress CLI on the computer running your client. Add <code class="text-foreground">pocketpress mcp</code> as a local server (stdio).</li>
						<li>In the server’s environment, set <code class="text-foreground">PP_AGENT_URL</code> to <code class="text-foreground">{window.location.origin}</code> and <code class="text-foreground">PP_AGENT_TOKEN</code> to the key. Keep the key out of chat.</li>
					</ol>
				</details>
			</div>
		</aside>

		<section aria-label="Credentials" class="overflow-hidden rounded-xl border border-border bg-card">
			{#if loading}
				<p role="status" class="p-5 text-sm text-muted-foreground">Loading credentials…</p>
			{:else if loadError}
				<div class="flex items-center justify-between gap-3 p-5">
					<p role="alert" class="text-sm text-destructive">{loadError}</p>
					<Button size="sm" onclick={loadKeys}>Try again</Button>
				</div>
			{:else if !keys.length}
				<div class="flex flex-col items-center px-6 py-14 text-center">
					<span class="mb-3 grid size-10 place-items-center rounded-xl border bg-background"><Icon name="key" class="size-5" /></span>
					<h2 class="text-sm font-medium">No credentials yet</h2>
					<p class="mt-1 max-w-xs text-sm text-muted-foreground">Create a key to connect your first agent.</p>
				</div>
			{:else}
				<ul class="divide-y divide-border">
					{#each keys as key (key.id)}
						{@const expired = key.expires_at !== null && Date.parse(key.expires_at) <= Date.now()}
						<li class="flex flex-wrap items-start justify-between gap-3 p-4">
							<div class="min-w-0 flex-1 basis-64">
								<div class="flex flex-wrap items-center gap-2">
									<h2 class="break-all font-medium">{key.name}</h2>
									<code class="text-xs text-muted-foreground">{key.prefix}…</code>
									<Badge variant={key.revoked_at || expired ? 'secondary' : 'outline'}>
										{key.revoked_at ? 'Revoked' : expired ? 'Expired' : 'Active'}
									</Badge>
								</div>
								{#if !key.revoked_at}
									<p class="mt-1 text-xs text-muted-foreground">
										{#if key.expires_at}
											{expired ? 'Expired' : 'Expires'} <time datetime={key.expires_at}>{new Date(key.expires_at).toLocaleString()}</time>
										{:else}
											Never expires
										{/if}
									</p>
								{/if}
								<details class="mt-2 text-xs text-muted-foreground">
									<summary class="w-fit cursor-pointer hover:text-foreground">
										{key.scopes.length} {key.scopes.length === 1 ? 'permission' : 'permissions'}
										{#if key.scopes.includes('content:publish')} · Publishing access{/if}
									</summary>
									<p class="mt-1 break-words leading-relaxed">{key.scopes.map(scope => permissions[scope] ?? scope).join(' · ')}</p>
								</details>
							</div>
							{#if !key.revoked_at}
								<Button size="sm" variant="outline" aria-label={'Revoke ' + key.name} onclick={() => { confirming = key; revokeError = ''; }}>
									Revoke
								</Button>
							{/if}
						</li>
					{/each}
				</ul>
			{/if}
		</section>
		<SettingsDialog open={!!confirming} onClose={() => confirming = null} busy={revoking}
			title="Revoke credential?"
			description={'Clients using the key for “' + (confirming?.name ?? '') + '” will lose access immediately.'}>
			<div class="space-y-3 p-5">
				{#if revokeError}<p role="alert" class="text-sm text-destructive">{revokeError}</p>{/if}
				<div class="flex justify-end gap-2">
					<Button variant="outline" disabled={revoking} onclick={() => confirming = null}>Cancel</Button>
					<Button variant="destructive" disabled={revoking} onclick={revoke}>{revoking ? 'Revoking…' : 'Confirm revoke'}</Button>
				</div>
			</div>
		</SettingsDialog>
	{:else}
		<p class="text-sm text-muted-foreground">Ask an owner to manage agent credentials.</p>
	{/if}
</div>
