<script module lang="ts">
	import type { MarkdownImportPreview, PostKind } from '$lib/api';

	// Only live during client-side navigation. Keep the document out of the
	// URL, browser history and storage, and never replay it on back/refresh.
	let pending: { kind: PostKind; preview: MarkdownImportPreview } | undefined;
</script>

<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import { goto } from '$app/navigation';
	import { ApiError, previewMarkdownImport } from '$lib/api';
	import Icon from '$lib/components/ui/icon/Icon.svelte';

	let { kind, apply, restoring = false, disabled = false }: {
		kind: PostKind;
		apply?: (preview: MarkdownImportPreview) => string;
		restoring?: boolean;
		disabled?: boolean;
	} = $props();

	let dragging = $state(false);
	let busy = $state(false);
	let error = $state('');
	let notice = $state('');
	let queued = $state.raw<MarkdownImportPreview>();
	let disposed = false;
	let timer: ReturnType<typeof setTimeout> | undefined;

	function showResult(preview: MarkdownImportPreview) {
		if (restoring) {
			queued = preview;
			return;
		}
		if (disabled || !apply) throw new Error('Wait for the editor to finish and drop the file again.');
		notice = apply(preview);
		timer = setTimeout(() => notice = '', 5500);
	}

	$effect(() => {
		if (!queued || restoring || disabled) return;
		const preview = queued;
		queued = undefined;
		untrack(() => showResult(preview));
	});

	function isFileDrag(event: DragEvent) {
		const data = event.dataTransfer;
		return (data?.types?.includes('Files') || data?.files?.length) &&
			!document.querySelector('[aria-modal="true"], dialog[open]');
	}

	function over(event: DragEvent) {
		if (!isFileDrag(event)) return;
		event.preventDefault();
		event.stopPropagation();
		dragging = true;
		if (event.dataTransfer) event.dataTransfer.dropEffect = disabled || busy || queued ? 'none' : 'copy';
	}

	function leave(event: DragEvent) {
		if (!event.relatedTarget) dragging = false;
	}

	async function drop(event: DragEvent) {
		dragging = false;
		if (!isFileDrag(event)) return;
		event.preventDefault();
		event.stopPropagation();
		if (disabled || busy || queued) return;
		const files = event.dataTransfer!.files;
		clearTimeout(timer);
		notice = error = '';
		if (files.length !== 1) {
			error = 'Drop one Markdown file at a time.';
			return;
		}
		// Browser access to the file list ends when the drop event returns.
		const file = files[0];
		busy = true;
		try {
			const { convertMarkdown, readMarkdownFile } = await import('$lib/markdown-import');
			const markdown = await readMarkdownFile(file);
			if (disposed) return;
			const { preview } = await previewMarkdownImport({
				filename: file.name, markdown, ...convertMarkdown(markdown)
			});
			if (disposed) return;
			const invalid = preview.errors.content_json || preview.errors.content_html;
			if (invalid) throw new Error(invalid);
			if (apply) {
				showResult(preview);
			} else {
				pending = { kind, preview };
				try {
					await goto(kind === 'page' ? '/pages/new' : '/posts/new');
				} finally {
					if (pending?.preview === preview) pending = undefined;
				}
			}
		} catch (err) {
			error = (err instanceof ApiError && Object.values(err.details ?? {})[0]) ||
				(err instanceof Error ? err.message : 'Unable to import Markdown.');
		} finally {
			busy = false;
		}
	}

	onMount(() => {
		if (apply && pending?.kind === kind) {
			queued = pending.preview;
			pending = undefined;
		}
		// Capture before contenteditable handles drops. Ignore internal block,
		// text and panel drags, and leave the media picker in control of uploads.
		window.addEventListener('dragover', over, true);
		window.addEventListener('dragleave', leave, true);
		window.addEventListener('drop', drop, true);
		return () => {
			disposed = true;
			clearTimeout(timer);
			window.removeEventListener('dragover', over, true);
			window.removeEventListener('dragleave', leave, true);
			window.removeEventListener('drop', drop, true);
		};
	});
</script>

{#if dragging && !disabled && !busy && !queued}
	<div class="pointer-events-none fixed inset-0 z-50 grid place-items-center bg-background/70 backdrop-blur-sm">
		<div class="rounded-xl border border-dashed border-foreground/50 bg-card px-10 py-8 text-center shadow-lg" role="status">
			<Icon name="code" class="mx-auto mb-3 size-6" />
			<p class="text-base font-medium">Drop Markdown {apply ? 'to add content' : 'to start a new ' + kind}</p>
			<p class="mt-1 text-sm text-muted-foreground">.md or .markdown · UTF-8 · Up to 1 MiB</p>
		</div>
	</div>
{:else if error || notice || busy || (queued && restoring)}
	<div class="fixed inset-x-4 bottom-6 z-50 mx-auto flex w-fit max-w-sm items-center gap-3 rounded-lg border border-border bg-popover px-4 py-3 text-sm text-popover-foreground shadow-lg">
		{#if error}
			<p role="alert">{error}</p>
			<button type="button" class="text-xs underline" onclick={() => error = ''}>Dismiss</button>
		{:else}
			<p role="status">{busy ? 'Reading Markdown…' : queued ? 'Restore or discard the local draft to insert your Markdown.' : notice}</p>
		{/if}
	</div>
{/if}
