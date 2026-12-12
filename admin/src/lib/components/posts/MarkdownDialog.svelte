<script lang="ts">
	import { untrack } from 'svelte';
	import { Dialog } from 'bits-ui';
	import { Button } from '$lib/components/ui/button';
	import Select from '$lib/components/ui/select/select.svelte';
	import { MAX_MARKDOWN_BYTES, callouts, calloutSnippet, markdownElement, snippets } from '$lib/markdown';

	let { initial, editing, onCancel, onApply }: {
		initial: string;
		editing: boolean;
		onCancel: () => void;
		onApply: (value: string) => void;
	} = $props();

	let source = $state(untrack(() => initial));
	let input: HTMLTextAreaElement;
	let preview = $state<HTMLDivElement>();
	let error = $state('');
	const oversized = $derived(source.length > MAX_MARKDOWN_BYTES || new TextEncoder().encode(source).length > MAX_MARKDOWN_BYTES);

	$effect(() => {
		const target = preview;
		const text = source;
		if (!target) return;
		target.replaceChildren();
		error = '';
		if (oversized || !text.trim()) return;
		try {
			const body = markdownElement(text);
			for (const link of body.querySelectorAll('a')) link.removeAttribute('href');
			target.append(body);
		} catch {
			error = 'The preview could not be generated. Check the Markdown nesting.';
			return;
		}
		const timer = setTimeout(() => void window.PocketPressMarkdown?.render(target), 250);
		return () => clearTimeout(timer);
	});

	function insert(text: string) {
		const start = input.selectionStart;
		const end = input.selectionEnd;
		const before = source.slice(0, start);
		const after = source.slice(end);
		const prefix = before && !before.endsWith('\n\n') ? (before.endsWith('\n') ? '\n' : '\n\n') : '';
		const suffix = after && !after.startsWith('\n\n') ? (after.startsWith('\n') ? '\n' : '\n\n') : '';
		input.setRangeText(prefix + text + suffix, start, end, 'end');
		source = input.value;
		input.focus();
	}

	function addCallout(value: string) {
		const kind = callouts.find((item) => item === value);
		if (!kind) return;
		if (callouts.some((type) => source === calloutSnippet(type))) {
			source = calloutSnippet(kind);
			input.focus();
			return;
		}
		const selected = source.slice(input.selectionStart, input.selectionEnd);
		if (selected) insert(`> [!${kind.toUpperCase()}]\n` + selected.replace(/^/gm, '> '));
		else insert(calloutSnippet(kind));
	}
</script>

<Dialog.Root open={true} onOpenChange={(open) => { if (!open) onCancel(); }}>
	<Dialog.Portal>
		<Dialog.Overlay class="fixed inset-0 z-50 bg-[var(--theme-overlay)]" />
		<Dialog.Content
			class="fixed top-1/2 left-1/2 z-50 flex h-[min(48rem,92dvh)] w-[min(72rem,96vw)] -translate-x-1/2 -translate-y-1/2 flex-col overflow-hidden rounded-xl border border-border bg-card text-foreground shadow-xl"
			onOpenAutoFocus={(event) => { event.preventDefault(); input?.focus(); }}
			onInteractOutside={(event) => event.preventDefault()}
		>
			<div class="flex flex-wrap items-center justify-between gap-3 border-b border-border px-5 py-4">
				<div>
					<Dialog.Title class="font-semibold">{editing ? 'Edit Markdown' : 'Insert Markdown'}</Dialog.Title>
					<Dialog.Description class="mt-0.5 text-xs text-muted-foreground">GitHub Flavored Markdown · $inline$ or $$display$$ for math.</Dialog.Description>
				</div>
				<div class="flex flex-wrap items-center gap-1.5">
					<Select label="Insert callout" placeholder="Callout" value="" items={callouts.map(value => ({ value, label: value }))} onValueChange={addCallout} />
					{#each Object.entries(snippets) as [key, text]}
						<Button variant="outline" size="sm" onclick={() => insert(text)}>{key === 'math' ? 'KaTeX' : key[0].toUpperCase() + key.slice(1)}</Button>
					{/each}
				</div>
			</div>
			<div class="grid min-h-0 flex-1 grid-rows-2 divide-y divide-border md:grid-cols-2 md:grid-rows-1 md:divide-x md:divide-y-0">
				<div class="flex min-h-0 flex-col bg-muted/25">
					<div class="px-5 pt-4 text-xs font-medium text-muted-foreground">Markdown</div>
					<textarea bind:this={input} aria-label="Markdown source" dir="ltr" spellcheck="false"
						class="min-h-0 flex-1 resize-none bg-transparent px-5 py-3 font-mono text-sm leading-6 outline-none"
						placeholder="Write or paste Markdown…" bind:value={source}></textarea>
				</div>
				<div class="flex min-h-0 min-w-0 flex-col">
					<div class="px-5 pt-4 text-xs font-medium text-muted-foreground">Preview</div>
					<div class="min-h-0 flex-1 overflow-auto px-5 py-3 text-[15px]" bind:this={preview} role="region" aria-label="Markdown preview"></div>
				</div>
			</div>
			<div class="flex items-center justify-end gap-2 border-t border-border px-5 py-3">
				{#if oversized || error}<span role="alert" class="mr-auto text-xs text-destructive">{oversized ? 'Markdown blocks can be up to 1 MiB.' : error}</span>{/if}
				<Button variant="ghost" onclick={onCancel}>Cancel</Button>
				<Button variant="primary" disabled={!source.trim() || oversized || !!error} onclick={() => onApply(source)}>
					{editing ? 'Apply changes' : 'Insert block'}
				</Button>
			</div>
		</Dialog.Content>
	</Dialog.Portal>
</Dialog.Root>
