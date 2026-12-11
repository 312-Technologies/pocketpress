<script lang="ts">
	import { auth } from '$lib/auth.svelte';
	import { ApiError, getSettings, updateSettings, type LocaleProfile, type Settings } from '$lib/api';
	import { languageName } from '$lib/language-name';
	import SettingsSection from '$lib/components/settings/SettingsSection.svelte';
	import SettingsRow from '$lib/components/settings/SettingsRow.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Textarea } from '$lib/components/ui/textarea/index.js';

	let { code }: { code: string } = $props();
	let settings = $state<Settings | null>(null);
	let draft = $state<LocaleProfile>({});
	let error = $state('');
	let saving = $state(false);
	let saved = $state(false);
	const owner = $derived(auth.user?.role === 'owner');
	const name = $derived(languageName(code, settings?.locale_profiles?.[code]?.label));
	const isDefault = $derived(code === settings?.locale);
	const fallback = $derived(settings && !isDefault ? settings.locale_profiles?.[settings.locale] : undefined);

	function available(site: Settings) {
		return site.multilingual_enabled && (site.available_locales ?? [site.locale]).includes(code);
	}

	function editableProfile(site: Settings) {
		const profile = { ...site.locale_profiles?.[code] };
		if (profile.label?.trim().toLowerCase() === code.toLowerCase()) delete profile.label;
		return profile;
	}

	async function load() {
		error = '';
		try {
			const result = await getSettings();
			settings = result.settings;
			draft = editableProfile(result.settings);
		} catch (err) {
			error = err instanceof Error ? err.message : 'Unable to load language settings.';
		}
	}

	$effect(() => { if (owner) void load(); });

	async function save(event: SubmitEvent) {
		event.preventDefault();
		if (saving || !settings) return;
		saving = true;
		saved = false;
		error = '';
		try {
			const latest = (await getSettings()).settings;
			if (!available(latest)) {
				settings = latest;
				return;
			}
			const result = await updateSettings({ locale_profiles: { ...latest.locale_profiles, [code]: { ...draft } } });
			settings = result.settings;
			draft = editableProfile(result.settings);
			saved = true;
		} catch (err) {
			error = err instanceof ApiError ? err.details?.locale_profiles || err.message : 'Unable to save language settings.';
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head><title>{name} · Language settings · {auth.adminTitle}</title></svelte:head>

<div class="mx-auto w-full max-w-[54rem]">
	<a href="/settings/general" class="text-sm text-muted-foreground hover:text-foreground">← General settings</a>
	<header class="mb-6 mt-3 flex items-center justify-between gap-3 border-b border-border pb-4">
		<h1 class="pp-page-title">{name}</h1>
		{#if owner && settings && available(settings)}
			<div class="flex items-center gap-3">
				{#if saved}<span role="status" class="text-xs text-muted-foreground">Saved</span>{/if}
				<Button type="submit" form="language-profile" size="sm" disabled={saving}>{saving ? 'Saving…' : 'Save'}</Button>
			</div>
		{/if}
	</header>
	{#if !owner}
		<p class="text-sm">You don't have access to this page. Ask an owner for access.</p>
	{:else}
		{#if error}<p role="alert" class="mb-3 text-sm text-destructive">{error}</p>{/if}
		{#if !settings}
			{#if error}<Button size="sm" variant="outline" onclick={load}>Retry</Button>
			{:else}<p role="status" class="text-sm text-muted-foreground">Loading settings…</p>{/if}
		{:else if !available(settings)}
			<p class="text-sm">This language is unavailable. Manage your publishing languages in General settings.</p>
		{:else}
			<form id="language-profile" onsubmit={save} oninput={() => saved = false}>
				<SettingsSection title="Language settings">
					<SettingsRow label="Language name" control="language-name">
						<Input id="language-name" maxlength={80} placeholder={languageName(code)} bind:value={draft.label} />
					</SettingsRow>
					<SettingsRow label="Localized site title" control="language-title">
						<Input id="language-title" maxlength={200} placeholder={fallback?.site_title || settings.site_name} bind:value={draft.site_title} />
					</SettingsRow>
					<SettingsRow label="Site description" control="language-description">
						<Textarea id="language-description" maxlength={500} placeholder={fallback?.description} bind:value={draft.description} />
					</SettingsRow>
					<SettingsRow label="Writing direction" control="language-direction">
						<select id="language-direction" class="rounded-md border border-control-border bg-control px-2 py-1 text-sm" value={draft.direction || (isDefault ? 'auto' : '')} onchange={e => { draft.direction = e.currentTarget.value as LocaleProfile['direction']; saved = false; }}>
							{#if !isDefault}<option value="">Use default ({fallback?.direction || 'auto'})</option>{/if}
							<option value="auto">Automatic</option>
							<option value="ltr">Left to right</option>
							<option value="rtl">Right to left</option>
						</select>
					</SettingsRow>
				</SettingsSection>
			</form>
		{/if}
	{/if}
</div>
