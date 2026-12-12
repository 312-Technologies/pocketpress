<script lang="ts">
	import { onMount } from 'svelte';
	import { auth } from '$lib/auth.svelte';
	import { adminFetch } from '$lib/api';
	import { listForms, type ManagedForm } from '$lib/forms';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Card } from '$lib/components/ui/card/index.js';
	import Icon from '$lib/components/ui/icon/Icon.svelte';
	import { Input } from '$lib/components/ui/input/index.js';
	import Select from '$lib/components/ui/select/select.svelte';
	import FormEmails from './FormEmails.svelte';

	type Settings = {
		smtp: { provider: string; from: string; base_url?: string; region?: string };
		plunk_base_url?: string;
		system_from: string;
		rules: Record<string, { recipient: string; email_field: string }>;
		failed: number;
		pexels: boolean;
	};
	type Data = { settings: Settings; storage: { driver: string; available: boolean; max_upload_mb: number } };
	const isOwner = $derived(auth.user?.role === 'owner');
	const providers = [
		{ value: 'plunk', label: 'Plunk (self-hosted)', group: 'API' },
		{ value: 'ses', label: 'Amazon SES', group: 'API' },
		{ value: 'brevo', label: 'Brevo', group: 'API' },
		{ value: 'mailersend', label: 'MailerSend', group: 'API' },
		{ value: 'smtp2go', label: 'SMTP2GO', group: 'API' },
		{ value: 'resend', label: 'Resend', group: 'SMTP' },
		{ value: 'lettr', label: 'Lettr', group: 'SMTP' },
		{ value: 'postmark', label: 'Postmark', group: 'SMTP' },
		{ value: 'sendgrid', label: 'SendGrid', group: 'SMTP' },
		{ value: 'system', label: 'Server SMTP', group: 'SMTP' }
	];
	let data = $state<Data>();
	let forms = $state<ManagedForm[]>([]);
	let formId = $state('');
	const selected = $derived(forms.find(form => form.id === formId));
	let provider = $state('resend');
	let from = $state('');
	let token = $state('');
	let baseUrl = $state('');
	let region = $state('');
	let accessKeyId = $state('');
	let pexels = $state('');
	let busy = $state(false);
	let error = $state('');
	let notice = $state('');
	let removing = $state('');
	const saved = $derived(data?.settings.smtp.provider);
	const sameEndpoint = $derived(saved === provider
		&& (provider !== 'plunk' || baseUrl === data?.settings.smtp.base_url)
		&& (provider !== 'ses' || region === data?.settings.smtp.region));
	const keyLabel = $derived(provider === 'ses' ? 'Secret access key' : provider === 'postmark'
		? 'Server API token' : provider === 'plunk' ? 'Secret API key' : 'API key');

	function selectProvider(value: string) {
		provider = value;
		token = accessKeyId = notice = error = '';
		baseUrl = data?.settings.plunk_base_url || data?.settings.smtp.base_url || '';
		region = data?.settings.smtp.region || '';
	}

	const section = 'space-y-4 p-5 compact:p-4';
	const heading = 'flex items-center gap-2 text-sm font-semibold';

	async function load() {
		const [config, list] = await Promise.all([adminFetch<Data>('/integrations'), listForms()]);
		data = config;
		forms = list.forms;
		const requested = new URLSearchParams(location.search).get('form');
		formId = forms.find(form => form.id === requested)?.id ?? forms[0]?.id ?? '';
		selectProvider(config.settings.smtp.provider || 'resend');
		from = config.settings.smtp.from;
	}

	async function run(action: () => Promise<void>, message = '') {
		if (busy) return;
		busy = true;
		notice = '';
		error = '';
		removing = '';
		try {
			await action();
			notice = message;
		} catch (err) {
			error = err instanceof Error ? err.message : 'Unable to update integrations.';
		} finally {
			busy = false;
		}
	}

	async function refresh() {
		data = await adminFetch<Data>('/integrations');
	}

	function saveMail(event: SubmitEvent) {
		event.preventDefault();
		void run(async () => {
			const extra = provider === 'plunk' ? { base_url: baseUrl } :
				provider === 'ses' ? { region, access_key_id: accessKeyId } : {};
			await adminFetch('/integrations/smtp', { method: 'PUT', body: JSON.stringify({ provider, from, token, ...extra }) });
			token = accessKeyId = '';
			await refresh();
			selectProvider(data!.settings.smtp.provider);
			from = data!.settings.smtp.from;
		}, 'Email settings saved.');
	}

	function saveStock(event: SubmitEvent) {
		event.preventDefault();
		void run(async () => {
			await adminFetch('/integrations/pexels', { method: 'PUT', body: JSON.stringify({ token: pexels }) });
			pexels = '';
			await refresh();
		}, 'Pexels connected.');
	}

	function remove(service: string) {
		void run(async () => {
			await adminFetch('/integrations/' + service, { method: 'DELETE' });
			if (service === 'smtp') { token = accessKeyId = from = region = ''; baseUrl = data?.settings.plunk_base_url || ''; }
			else pexels = '';
			await refresh();
		}, 'Connection removed.');
	}

	onMount(() => { if (isOwner) void run(load); });
</script>

<svelte:head><title>Integrations</title></svelte:head>

{#snippet disconnect(service: string)}
	{#if removing === service}
		<p class="text-xs">{service === 'smtp' ? 'Disconnect the email provider and remove all form notifications and queued email?' : 'Disconnect Pexels? Imported images stay in Media.'}</p>
		<Button size="sm" onclick={() => removing = ''}>Cancel</Button>
		<Button size="sm" variant="destructive" onclick={() => remove(service)}>Confirm disconnect</Button>
	{:else}
		<Button size="sm" variant="ghost" disabled={busy} onclick={() => removing = service}>Disconnect</Button>
	{/if}
{/snippet}

<h1 class="pp-page-title mb-5">Integrations</h1>
{#if !isOwner}
	<p class="text-sm text-muted-foreground">Only the site owner can manage integrations.</p>
{:else}
	{#if error}
		<p class="mb-4 text-sm text-destructive" role="alert">{error}
			{#if !data}<Button size="sm" onclick={() => run(load)}>Retry</Button>{/if}
		</p>
	{:else if notice || busy}
		<p role="status" class="mb-4 text-[13px] text-muted-foreground">{busy ? 'Working…' : notice}</p>
	{/if}
	{#if data}
		{@const settings = data.settings}
		<div class="grid min-w-0 items-start gap-5 text-[13px] lg:grid-cols-[minmax(0,1.3fr)_minmax(0,1fr)]">
			<Card>
				<form class={section} onsubmit={saveMail}>
					<h2 class={heading}><Icon name="send" /> Form email</h2>
					<div class="space-y-1.5">
						<label for="provider">Email provider</label>
						<Select id="provider" label="Email provider" value={provider} items={providers} triggerClass="w-full" disabled={busy}
							onValueChange={selectProvider} />
					</div>
					{#if provider === 'system'}
						{#if settings.system_from}
							<p>Send through the server relay as {settings.system_from}.</p>
						{:else}
							<p class="break-words text-xs leading-5 text-muted-foreground">Set PP_PUBLIC_URL, PP_SMTP_ADDR, PP_SMTP_FROM and your relay credentials on the server, then restart PocketPress.</p>
						{/if}
					{:else}
						{#if provider === 'plunk'}
							<div class="space-y-1.5">
								<label for="plunk-url">Plunk API base URL</label>
								<Input id="plunk-url" type="url" required bind:value={baseUrl} disabled={busy}
									readonly={!!settings.plunk_base_url} placeholder="https://api.example.com" />
								<p class="text-xs leading-5 text-muted-foreground">
									{#if settings.plunk_base_url}
										Set by PP_PLUNK_BASE_URL on the server.
									{:else}
										Enter your public HTTPS API URL. For a private Docker network, set PP_PLUNK_BASE_URL on the server.
									{/if}
									{#if saved === 'plunk' && !sameEndpoint}Enter a new key for the changed URL.{/if}
								</p>
							</div>
						{:else if provider === 'ses'}
							<label class="block space-y-1.5">
								<span>AWS region</span>
								<Input bind:value={region} required placeholder="eu-central-1" disabled={busy} />
							</label>
							<label class="block space-y-1.5">
								<span>Access key ID</span>
								<Input bind:value={accessKeyId} autocomplete="off" disabled={busy} required={!sameEndpoint || !!token}
									placeholder={sameEndpoint ? 'Leave both keys blank to keep them' : 'AWS access key ID'} />
							</label>
							<p class="text-xs text-muted-foreground">Use AWS API credentials with ses:SendEmail permission in this region.</p>
						{/if}
						<label class="block space-y-1.5">
							<span>Verified sender</span>
							<Input type="email" placeholder="forms@example.com" bind:value={from} required disabled={busy} />
						</label>
						<label class="block space-y-1.5">
							<span>{keyLabel}</span>
							<Input type="password" autocomplete="new-password" bind:value={token} required={!sameEndpoint || !!accessKeyId} disabled={busy}
								placeholder={sameEndpoint ? 'Leave blank to keep the current key' : 'Enter a new key'} />
						</label>
					{/if}
					<div class="flex flex-wrap items-center gap-2">
						<Button size="sm" variant="primary" type="submit" disabled={busy || (provider === 'system' && !settings.system_from)}>Save provider</Button>
						{#if saved}
							<Button size="sm" disabled={busy || !sameEndpoint || !!accessKeyId || !!token || (provider !== 'system' && from !== settings.smtp.from)}
								onclick={() => run(() => adminFetch('/integrations/smtp/test', { method: 'POST' }), 'Test sent to ' + auth.user?.email + '.')}>Send test to me</Button>
							{@render disconnect('smtp')}
						{/if}
					</div>
				</form>
				<div class={'border-t border-border ' + section}>
					<h3 class="font-semibold">Form notifications</h3>
					{#if settings.failed}
						<p role="alert">{settings.failed} failed deliveries
							<Button size="sm" disabled={busy} onclick={() => run(async () => { await adminFetch('/integrations/smtp/retry', { method: 'POST' }); await refresh(); }, 'Queued for retry.')}>Retry failed emails</Button>
						</p>
					{/if}
					{#if !saved}
						<p class="text-muted-foreground">Save a provider to configure notifications for each form.</p>
					{:else if selected}
						<Select label="Form" value={formId} items={forms.map(f => ({ value: f.id, label: f.draft.name }))}
							triggerClass="w-full" onValueChange={value => formId = value} />
						{#key selected.id}
							<FormEmails form={selected} saved={settings.rules[formId]} onSave={rule => settings.rules[selected!.id] = rule} />
						{/key}
					{:else}
						<Button href="/forms/new" size="sm">Create a form</Button>
					{/if}
				</div>
			</Card>
			<div class="min-w-0 space-y-5">
				<Card class={section}>
					<h2 class={heading}><Icon name="database" /> Media storage</h2>
					<dl class="space-y-2.5">
						<div class="flex justify-between gap-3"><dt class="text-muted-foreground">New uploads</dt>
							<dd class="font-medium">{data.storage.driver === 's3' ? 'S3-compatible storage' : 'Local disk'}</dd>
						</div>
						<div class="flex justify-between gap-3"><dt class="text-muted-foreground">Upload limit</dt><dd>{data.storage.max_upload_mb} MB</dd></div>
					</dl>
					{#if !data.storage.available}<p role="alert" class="text-destructive">The selected storage driver is unavailable.</p>{/if}
					<Button href="/media" size="sm">Open media library</Button>
				</Card>
				<Card>
					<form class={section} onsubmit={saveStock}>
						<h2 class={heading}><Icon name="mediaImage" /> Stock images</h2>
						{#if settings.pexels}
							<p>Pexels is connected. <a href="/media?stock=pexels" class="underline">Browse photos</a></p>
						{:else}
							<p class="leading-5 text-muted-foreground">Search Pexels in the media library and image picker. <a class="underline" href="https://www.pexels.com/api/" target="_blank" rel="noreferrer">Get an API key</a></p>
						{/if}
						<label class="block space-y-1.5">
							<span>Pexels API key</span>
							<Input type="password" autocomplete="new-password" bind:value={pexels} required disabled={busy} placeholder={settings.pexels ? 'Enter a replacement key' : 'Enter your key'} />
						</label>
						<div class="flex flex-wrap items-center gap-2">
							<Button type="submit" size="sm" disabled={busy || !pexels.trim()}>{settings.pexels ? 'Replace key' : 'Connect Pexels'}</Button>
							{#if settings.pexels}{@render disconnect('pexels')}{/if}
						</div>
					</form>
				</Card>
			</div>
		</div>
	{/if}
{/if}
