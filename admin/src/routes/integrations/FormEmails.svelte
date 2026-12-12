<script lang="ts">
	import { adminFetch } from '$lib/api';
	import type { ManagedForm } from '$lib/forms';
	import { Button } from '$lib/components/ui/button/index.js';
	import Checkbox from '$lib/components/ui/checkbox/checkbox.svelte';
	import { Input } from '$lib/components/ui/input/index.js';
	import Select from '$lib/components/ui/select/select.svelte';

	let { form, saved, onSave }: {
		form: ManagedForm;
		saved: { recipient: string; email_field: string } | undefined;
		onSave: (value: { recipient: string; email_field: string }) => void;
	} = $props();

	const fields = $derived((form.published ?? form.draft).fields
		.filter(field => field.type === 'email')
		.map(field => ({ label: field.label, value: field.key })));
	let team = $state(false);
	let visitor = $state(false);
	let recipient = $state('');
	let emailField = $state('');
	let busy = $state(false);
	let error = $state('');
	let success = $state(false);

	$effect(() => {
		team = !!saved?.recipient;
		recipient = saved?.recipient ?? '';
		visitor = !!saved?.email_field;
		emailField = saved?.email_field || fields[0]?.value || '';
	});

	async function save(event: SubmitEvent) {
		event.preventDefault();
		if (busy) return;
		const rule = { recipient: team ? recipient.trim() : '', email_field: visitor ? emailField : '' };
		busy = true;
		error = '';
		success = false;
		try {
			await adminFetch('/integrations/forms/' + encodeURIComponent(form.id), { method: 'PUT', body: JSON.stringify(rule) });
			onSave(rule);
			success = true;
		} catch (err) {
			error = err instanceof Error ? err.message : 'Unable to save email settings.';
		} finally {
			busy = false;
		}
	}
</script>

<form class="space-y-4" onsubmit={save}>
	<div class="flex items-center gap-2">
		<Checkbox id="notify-team" bind:checked={team} disabled={busy} onCheckedChange={() => success = false} />
		<label for="notify-team">Send a copy of each response to the team</label>
	</div>
	{#if team}
		<label class="block space-y-1.5 pl-6">
			<span>Notification address</span>
			<Input type="email" placeholder="team@example.com" required bind:value={recipient} disabled={busy} oninput={() => success = false} />
		</label>
	{/if}
	<div class="flex items-center gap-2">
		<Checkbox id="confirm-visitor" bind:checked={visitor} disabled={busy || (!fields.length && !visitor)} onCheckedChange={() => success = false} />
		<label for="confirm-visitor">Send the visitor a confirmation</label>
	</div>
	{#if !fields.length}
		<p class="pl-6 text-xs text-muted-foreground">Add an email field to the form and publish it to enable confirmations.</p>
	{:else if visitor}
		<div class="space-y-2 pl-6">
			<p>Visitor email field</p>
			<Select label="Visitor email field" items={fields} value={emailField} disabled={busy}
				triggerClass="w-full" onValueChange={value => { emailField = value; success = false; }} />
			<p class="text-xs text-muted-foreground">Visitors receive a short receipt when they provide an address.</p>
		</div>
	{/if}
	<div class="flex flex-wrap items-center gap-3">
		<Button type="submit" size="sm" disabled={busy || (visitor && !fields.some(field => field.value === emailField))}>Save notifications</Button>
		{#if success}<span role="status" class="text-xs text-muted-foreground">Notifications saved.</span>{/if}
	</div>
	{#if error}<p role="alert" class="text-destructive">{error}</p>{/if}
</form>
