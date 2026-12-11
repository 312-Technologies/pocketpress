<script lang="ts">
	import { Dialog } from 'bits-ui';
	import { Button } from '$lib/components/ui/button/index.js';
	import Icon from '$lib/components/ui/icon/Icon.svelte';

	let { toolbar = false, inline = false }: { toolbar?: boolean; inline?: boolean } = $props();
	let choosing = $state(false);
	const choices = [
		{ label: 'Post', icon: 'journal', href: '/templates/post/new', detail: 'Articles, reviews and updates with categories and tags.' },
		{ label: 'Page', icon: 'page', href: '/templates/page/new', detail: 'Standalone pages like About, Contact or a landing page.' }
	] as const;
</script>

{#snippet typeChoices()}
	{#each choices as choice}
		<a href={choice.href} aria-label={choice.label} onclick={() => choosing = false}
			class="group flex items-center gap-3 rounded-lg border border-border bg-background/40 p-4 text-left transition-colors hover:border-foreground/30 hover:bg-muted/60">
			<span class="grid size-10 shrink-0 place-items-center rounded-lg border border-border bg-card"><Icon name={choice.icon} class="size-5" /></span>
			<span class="flex-1"><strong class="block text-sm font-medium">{choice.label}</strong>
				<span class="mt-0.5 block text-xs leading-relaxed text-muted-foreground">{choice.detail}</span>
			</span>
			<Icon name="navArrowRight" class="size-4 text-muted-foreground motion-safe:transition-transform motion-safe:group-hover:translate-x-0.5" />
		</a>
	{/each}
{/snippet}

{#if inline}
	{@render typeChoices()}
{:else}
	<Dialog.Root bind:open={choosing}>
		<Dialog.Trigger>
			{#snippet child({ props })}
				{#if toolbar}
					<Button {...props} aria-label="Create a template" title="Create a template" size="sm" variant="outline" class="shrink-0 max-sm:px-2">
						<Icon name="plus" /><span class="hidden sm:inline">New</span>
					</Button>
				{:else}
					<Button {...props} size="sm" variant="primary"><Icon name="plus" />New template</Button>
				{/if}
			{/snippet}
		</Dialog.Trigger>
		<Dialog.Portal>
			<Dialog.Overlay class="fixed inset-0 z-50 bg-[var(--theme-overlay)] backdrop-blur-sm" />
			<Dialog.Content class="fixed top-1/2 left-1/2 z-60 w-[calc(100%-2rem)] max-w-md -translate-x-1/2 -translate-y-1/2 rounded-xl border border-border bg-card p-5 shadow-xl">
				<Dialog.Title class="text-lg font-semibold tracking-tight">New template</Dialog.Title>
				<Dialog.Description class="mt-1 mb-4 text-sm text-muted-foreground">What will you use this template for?</Dialog.Description>
				<div class="grid gap-2">{@render typeChoices()}</div>
				<div class="mt-4 flex justify-end"><Dialog.Close class="rounded-md px-3 py-1.5 text-sm hover:bg-muted">Cancel</Dialog.Close></div>
			</Dialog.Content>
		</Dialog.Portal>
	</Dialog.Root>
{/if}
