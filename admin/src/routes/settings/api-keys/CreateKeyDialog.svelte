<script lang="ts">
	import { tick } from 'svelte';
	import { Dialog } from 'bits-ui';
	import { Button, buttonVariants } from '$lib/components/ui/button/index.js';
	import Icon from '$lib/components/ui/icon/Icon.svelte';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import Select from '$lib/components/ui/select/select.svelte';
	import { expirationFor, expirationOptions } from './expiration';
	import { ApiError, createAPIKey, type APIKey, type APIKeyPermission, type APIKeyScope } from '$lib/api';

	let { permissions, disabled, onCreate }: {
		permissions: APIKeyPermission[];
		disabled: boolean;
		onCreate: (key: APIKey) => void;
	} = $props();

	const writer: APIKeyScope[] = [
		'content:read', 'draft:read', 'draft:write', 'taxonomy:read', 'templates:read', 'media:read'
	];
	const presets: { label: string; description: string; scopes: APIKeyScope[] }[] = [
		{ label: 'Reader', description: 'Read published content only.', scopes: ['content:read'] },
		{ label: 'Draft writer', description: 'Read content and save drafts without publishing.', scopes: writer },
		{ label: 'Publisher', description: 'Write drafts, publish, schedule and unpublish content.', scopes: [...writer, 'content:publish'] }
	];

	let open = $state(false);
	let name = $state('');
	let expiry = $state('never');
	let scopes = $state<APIKeyScope[]>(['content:read']);
	let creating = $state(false);
	let error = $state('');
	let fields = $state<Record<string, string>>({});
	let receipt = $state<{ name: string; key: string } | null>(null);
	let copyState = $state<'idle' | 'copied' | 'failed'>('idle');
	let copyButton = $state<HTMLButtonElement | null>(null);
	let nameField = $state<HTMLInputElement | null>(null);
	let expanded = $state(false);

	const active = $derived(presets.find(p => p.scopes.length === scopes.length && p.scopes.every(s => scopes.includes(s))));
	const sensitive = $derived(permissions.some(p => p.group.startsWith('Administration') && scopes.includes(p.scope)));
	const groups = $derived([...new Set(permissions.map(p => p.group))].map(group => ({
		group, items: permissions.filter(p => p.group === group)
	})));
	const operations = $derived.by(() => {
		const unavailable = new Set(permissions.filter(p => !scopes.includes(p.scope)).flatMap(p => p.operations ?? []));
		const selected = permissions.filter(p => scopes.includes(p.scope)).flatMap(p => p.operations ?? []);
		return [...new Set(selected.filter(op => !unavailable.has(op)))].sort();
	});

	function reset() {
		name = '';
		expiry = 'never';
		scopes = ['content:read'];
		error = '';
		fields = {};
		expanded = false;
		receipt = null;
		copyState = 'idle';
	}

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		if (creating || receipt || !name.trim() || !scopes.length || disabled) return;
		creating = true;
		error = '';
		fields = {};
		try {
			const { api_key, key } = await createAPIKey({
				name: name.trim(), scopes,
				expires_at: expirationFor(expiry)
			});
			// Only the metadata goes back to the list. The secret lives in this dialog.
			receipt = { name: api_key.name, key };
			onCreate(api_key);
			await tick();
			copyButton?.focus();
		} catch (err) {
			if (err instanceof ApiError && err.code === 'validation_failed') {
				fields = err.details ?? {};
				if (fields.scopes) expanded = true;
			}
			error = err instanceof Error ? err.message : 'Unable to create the key. Try again.';
		} finally {
			creating = false;
		}
	}

	async function copyKey() {
		const current = receipt;
		if (!current) return;
		try {
			await navigator.clipboard.writeText(current.key);
			if (receipt === current) copyState = 'copied';
		} catch {
			if (receipt === current) copyState = 'failed';
		}
	}
</script>

<Dialog.Root bind:open onOpenChange={next => { if (!next) reset(); }}>
	<Dialog.Trigger class={buttonVariants({ variant: 'primary' })} {disabled}>
		<Icon name="plus" /> Create API key
	</Dialog.Trigger>
	<Dialog.Portal>
		<Dialog.Overlay class="fixed inset-0 z-50 bg-[var(--theme-overlay)] backdrop-blur-sm" />
		<Dialog.Content
			class="fixed top-1/2 left-1/2 z-60 flex max-h-[calc(100dvh-2rem)] w-[calc(100%-2rem)] max-w-lg -translate-x-1/2 -translate-y-1/2 flex-col overflow-hidden rounded-xl border border-border bg-card text-foreground shadow-xl"
			onOpenAutoFocus={event => { event.preventDefault(); nameField?.focus(); }}
			onInteractOutside={event => { if (creating || receipt) event.preventDefault(); }}
			onEscapeKeydown={event => { if (creating || (receipt && copyState !== 'copied')) event.preventDefault(); }}
		>
			{#if receipt}
				<div class="space-y-4 overflow-auto p-5">
					<Dialog.Title class="text-lg font-semibold tracking-tight">Copy your API key</Dialog.Title>
					<Dialog.Description class="break-words text-sm text-muted-foreground">
						Save the key for “{receipt.name}” somewhere secure. You won’t see it again after closing this window.
					</Dialog.Description>
					<code class="block cursor-text select-all break-all rounded-lg border bg-background p-3 text-sm">{receipt.key}</code>
					{#if copyState === 'failed'}
						<p role="alert" class="text-xs text-destructive">Unable to copy. Select the key above and copy it manually.</p>
					{/if}
					<div class="flex justify-end gap-2">
						<Dialog.Close class={buttonVariants({ variant: 'outline' })}>Done</Dialog.Close>
						<Button variant="primary" bind:ref={copyButton} onclick={copyKey} aria-live="polite">
							<Icon name={copyState === 'copied' ? 'check' : 'copy'} /> {copyState === 'copied' ? 'Copied' : 'Copy key'}
						</Button>
					</div>
				</div>
			{:else}
				<div class="shrink-0 px-5 pt-5">
					<Dialog.Title class="text-lg font-semibold tracking-tight">Create API key</Dialog.Title>
					<Dialog.Description class="mt-1 text-sm text-muted-foreground">Use a separate key for each server integration.</Dialog.Description>
				</div>
				<form class="flex min-h-0 flex-col" onsubmit={submit}>
					<div class="min-h-0 space-y-5 overflow-y-auto overscroll-contain p-5">
						<div class="space-y-1.5">
							<Label for="api-key-name">Name</Label>
							<Input id="api-key-name" bind:ref={nameField} bind:value={name} placeholder="Blog automation" autocomplete="off" required
								aria-invalid={!!fields.name} aria-describedby={fields.name ? 'key-name-error' : undefined} />
							{#if fields.name}<p id="key-name-error" class="text-xs text-destructive">{fields.name}</p>{/if}
						</div>
						<fieldset class="min-w-0 space-y-2">
							<legend class="mb-1.5 text-sm font-medium">Permissions</legend>
							<div class="grid grid-cols-3 gap-1 rounded-lg border bg-muted/50 p-1">
								{#each presets as preset}
									<button type="button" aria-pressed={active === preset}
										disabled={!preset.scopes.every(s => permissions.some(p => p.scope === s))}
										class="rounded-md border border-transparent py-2 text-xs font-medium text-muted-foreground transition-colors hover:text-foreground aria-pressed:border-border aria-pressed:bg-background aria-pressed:text-foreground aria-pressed:shadow-sm disabled:opacity-50"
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
								<div class="mt-2 divide-y overflow-hidden rounded-lg border">
									{#each groups as group}
										<details class="group/category">
											<summary class="flex cursor-pointer list-none items-center gap-2 px-3 py-2.5 text-xs font-medium hover:bg-muted/50">
												{group.group}
												<span class="ml-auto text-muted-foreground">{group.items.filter(p => scopes.includes(p.scope)).length} / {group.items.length}</span>
												<Icon name="navArrowDown" class="size-3.5 group-open/category:rotate-180" />
											</summary>
											<div class="space-y-3 border-t bg-background/40 p-3">
												{#each group.items as item (item.scope)}
													<label class="flex cursor-pointer items-start gap-2.5 text-xs">
														<input type="checkbox" class="mt-0.5 accent-foreground" value={item.scope} bind:group={scopes} />
														<span class="min-w-0">
															<span class="font-medium">{item.label}</span>
															<span class="ml-1 break-all text-muted-foreground">{item.scope}</span>
															<span class="mt-0.5 block leading-relaxed text-muted-foreground">{item.description}</span>
														</span>
													</label>
												{/each}
											</div>
										</details>
									{/each}
								</div>
								{#if operations.length}
									<details class="mt-3 text-xs text-muted-foreground">
										<summary class="cursor-pointer">View {operations.length} permitted Admin API operations</summary>
										<ul class="mt-2 space-y-1 rounded-md border p-3">
											{#each operations as operation}
												<li class="break-all">{operation.replace(' ', ' /api/admin/v1/')}</li>
											{/each}
										</ul>
									</details>
								{/if}
							</details>
							{#if fields.scopes}<p class="text-xs text-destructive">{fields.scopes}</p>{/if}
						</fieldset>
						<div class="space-y-1.5">
							<Label for="key-expiry">Expiration</Label>
							<Select id="key-expiry" label="Expiration" value={expiry} items={expirationOptions}
								triggerClass="w-full h-[var(--field-height)] text-[length:var(--control-font-size)]"
								invalid={!!fields.expires_at} describedBy={fields.expires_at ? 'expiry-error' : undefined}
								onValueChange={value => { if (value) expiry = value; }} />
							{#if fields.expires_at}<p id="expiry-error" class="text-xs text-destructive">{fields.expires_at}</p>{/if}
						</div>
					</div>
					<div class="shrink-0 space-y-3 border-t px-5 py-4">
						{#if sensitive}
							<p class="text-xs text-destructive">Sensitive access selected. Only use this key on a trusted server.</p>
						{:else if scopes.includes('content:publish')}
							<p class="flex items-start gap-2 text-xs text-foreground"><Icon name="shieldCheck" /> This key can publish and take content offline.</p>
						{/if}
						{#if error}<p role="alert" class="text-sm text-destructive">{error}</p>{/if}
						<div class="flex justify-end gap-2">
							<Dialog.Close class={buttonVariants({ variant: 'outline' })} disabled={creating}>Cancel</Dialog.Close>
							<Button type="submit" variant="primary" disabled={creating || !name.trim() || !scopes.length || disabled}>{creating ? 'Creating…' : 'Create key'}</Button>
						</div>
					</div>
				</form>
			{/if}
		</Dialog.Content>
	</Dialog.Portal>
</Dialog.Root>
