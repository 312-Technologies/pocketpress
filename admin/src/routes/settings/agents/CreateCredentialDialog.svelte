<script lang="ts" module>
	import type { AgentScope } from '$lib/api';

	export const permissions: Record<AgentScope, string> = {
		'content:read': 'Read content',
		'draft:write': 'Write drafts',
		'media:read': 'Read media',
		'preview:read': 'Create previews',
		'media:write': 'Upload media',
		'content:publish': 'Publish and edit live content'
	};
	const scopeOptions = Object.keys(permissions) as AgentScope[];
	const defaultScopes: AgentScope[] = ['content:read', 'draft:write', 'media:read', 'preview:read'];
	const presets: { label: string; scopes: AgentScope[]; description: string }[] = [
		{ label: 'Reader', scopes: ['content:read', 'media:read'], description: 'Read content and browse the media library.' },
		{ label: 'Draft writer', scopes: defaultScopes, description: 'Read content and media, write drafts and create previews.' },
		{ label: 'Publisher', scopes: [...defaultScopes, 'content:publish'], description: 'Write drafts, preview changes and publish content.' }
	];
</script>

<script lang="ts">
	import { tick } from 'svelte';
	import { ApiError, createAgentKey, type AgentKey } from '$lib/api';
	import SettingsDialog from '$lib/components/settings/SettingsDialog.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import Checkbox from '$lib/components/ui/checkbox/checkbox.svelte';
	import Icon from '$lib/components/ui/icon/Icon.svelte';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import Select from '$lib/components/ui/select/select.svelte';
	import { expirationFor, expirationOptions } from '../api-keys/expiration';

	let { disabled, onCreate }: { disabled: boolean; onCreate: (key: AgentKey) => void } = $props();

	let open = $state(false);
	let name = $state('');
	let scopes = $state<AgentScope[]>([...defaultScopes]);
	let expanded = $state(false);
	let expiry = $state('never');
	let creating = $state(false);
	let error = $state('');
	let issued = $state<{ name: string; token: string } | null>(null);
	let copyStatus = $state<'idle' | 'copied' | 'failed'>('idle');
	let tokenInput = $state<HTMLInputElement | null>(null);
	let copyButton = $state<HTMLButtonElement | null>(null);
	const active = $derived(presets.find(p => p.scopes.length === scopes.length && p.scopes.every(s => scopes.includes(s))));

	function close() {
		open = false;
		issued = null;
		name = '';
		scopes = [...defaultScopes];
		expanded = false;
		expiry = 'never';
		error = '';
		copyStatus = 'idle';
	}

	async function create(event: SubmitEvent) {
		event.preventDefault();
		if (creating || disabled || issued || !name.trim() || !scopes.length) return;
		creating = true;
		error = '';
		try {
			const { key, token } = await createAgentKey(name.trim(), scopes, expirationFor(expiry));
			issued = { name: key.name, token };
			onCreate(key);
			await tick();
			copyButton?.focus();
		} catch (err) {
			if (err instanceof ApiError && err.details?.scopes) expanded = true;
			error = (err instanceof ApiError && Object.values(err.details ?? {}).join(' ')) ||
				(err instanceof Error ? err.message : 'Unable to create credential.');
		} finally {
			creating = false;
		}
	}

	async function copyToken() {
		const current = issued;
		if (!current) return;
		try {
			await navigator.clipboard.writeText(current.token);
			if (issued === current) copyStatus = 'copied';
		} catch {
			if (issued !== current) return;
			tokenInput?.focus();
			tokenInput?.select();
			copyStatus = 'failed';
		}
	}
</script>

<Button variant="primary" {disabled} onclick={() => open = true}><Icon name="plus" /> Create credential</Button>
<SettingsDialog {open} onClose={close} busy={creating} protect={!!issued}
	title={issued ? 'Copy your agent key' : 'Create credential'}
	description={issued ? 'The key for “' + issued.name + '” is shown only once. Store it somewhere secure.' : 'Choose what this agent can do in PocketPress.'}>
	{#if issued}
		<div class="space-y-4 overflow-auto p-5">
			<Input bind:ref={tokenInput} value={issued.token} readonly aria-label="Agent key" class="select-all" />
			{#if copyStatus === 'failed'}
				<p role="alert" class="text-xs text-destructive">Key selected. Use your keyboard shortcut to copy it.</p>
			{/if}
			<div class="flex justify-end gap-2">
				<Button variant="outline" onclick={close}>Done</Button>
				<Button variant="primary" bind:ref={copyButton} onclick={copyToken} aria-live="polite">
					<Icon name={copyStatus === 'copied' ? 'check' : 'copy'} /> {copyStatus === 'copied' ? 'Copied' : 'Copy key'}
				</Button>
			</div>
		</div>
	{:else}
		<form class="flex min-h-0 flex-col" onsubmit={create}>
			<div class="min-h-0 space-y-5 overflow-y-auto overscroll-contain p-5">
				<div class="space-y-1.5">
					<Label for="agent-name">Agent name</Label>
					<Input id="agent-name" bind:value={name} required maxlength={120} placeholder="Editorial assistant" autocomplete="off" disabled={creating} />
				</div>
				<fieldset class="min-w-0 space-y-2" disabled={creating}>
					<legend class="mb-1.5 text-sm font-medium">Permissions</legend>
					<div class="grid grid-cols-3 gap-1 rounded-lg border bg-muted/50 p-1">
						{#each presets as preset}
							<button type="button" aria-pressed={active === preset}
								class="rounded-md border border-transparent py-2 text-xs font-medium text-muted-foreground transition-colors hover:text-foreground aria-pressed:border-border aria-pressed:bg-background aria-pressed:text-foreground aria-pressed:shadow-sm"
								onclick={() => scopes = [...preset.scopes]}>{preset.label}</button>
						{/each}
					</div>
					<p class="text-xs text-muted-foreground">{active?.description ?? 'Custom permissions selected.'}</p>
					<details bind:open={expanded} class="group/permissions">
						<summary class="flex cursor-pointer list-none items-center gap-1.5 py-1 text-xs font-medium">
							<Icon name="navArrowRight" class="size-3.5 transition-transform group-open/permissions:rotate-90" />
							Customize permissions
							<span class="ml-auto font-normal text-muted-foreground">{scopes.length} selected</span>
						</summary>
						<div class="mt-2 grid gap-3 rounded-lg border p-3 sm:grid-cols-2">
							{#each scopeOptions as scope (scope)}
								<label class="flex cursor-pointer items-center gap-2 text-[13px]">
									<Checkbox checked={scopes.includes(scope)} disabled={creating}
										onCheckedChange={checked => scopes = checked ? [...scopes, scope] : scopes.filter(s => s !== scope)} />
									{permissions[scope]}
								</label>
							{/each}
						</div>
					</details>
					{#if !scopes.length}<p class="text-xs text-destructive">Select at least one permission.</p>{/if}
				</fieldset>
				<div class="space-y-1.5">
					<Label for="agent-expiry">Expiration</Label>
					<Select id="agent-expiry" label="Expiration" value={expiry} items={expirationOptions} disabled={creating}
						triggerClass="w-full h-[var(--field-height)] text-[length:var(--control-font-size)]"
						onValueChange={value => { if (value) expiry = value; }} />
				</div>
			</div>
			<footer class="shrink-0 space-y-3 border-t border-border px-5 py-4">
				{#if scopes.includes('content:publish')}
					<p class="flex items-start gap-2 text-xs" role="status"><Icon name="shieldCheck" /> This agent can publish and schedule content on your site.</p>
				{/if}
				{#if error}<p role="alert" class="text-sm text-destructive">{error}</p>{/if}
				<div class="flex justify-end gap-2">
					<Button variant="outline" disabled={creating} onclick={close}>Cancel</Button>
					<Button type="submit" variant="primary" disabled={creating || disabled || !name.trim() || !scopes.length}>
						{creating ? 'Creating…' : 'Create credential'}
					</Button>
				</div>
			</footer>
		</form>
	{/if}
</SettingsDialog>
