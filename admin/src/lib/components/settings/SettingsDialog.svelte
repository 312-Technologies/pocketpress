<script lang="ts">
	import { Dialog } from 'bits-ui';
	import type { Snippet } from 'svelte';
	import { cn } from '$lib/utils';

	let { open, title, description, onClose, busy = false, protect = false, wide = false, children }: {
		open: boolean;
		title: string;
		description: string;
		onClose: () => void;
		busy?: boolean;
		protect?: boolean;
		wide?: boolean;
		children: Snippet;
	} = $props();
</script>

<Dialog.Root {open} onOpenChange={next => { if (!next) onClose(); }}>
	<Dialog.Portal>
		<Dialog.Overlay class="fixed inset-0 z-50 bg-[var(--theme-overlay)] backdrop-blur-sm" />
		<Dialog.Content
			class={cn('fixed inset-0 z-60 m-auto flex h-fit max-h-[calc(100dvh-2rem)] w-[calc(100%-2rem)] flex-col rounded-xl border border-border bg-card text-foreground shadow-xl', wide ? 'max-w-3xl' : 'max-w-lg')}
			onInteractOutside={event => { if (busy || protect) event.preventDefault(); }}
			onEscapeKeydown={event => { if (busy || protect) event.preventDefault(); }}
		>
			<div class="shrink-0 px-5 pt-5">
				<Dialog.Title class="text-lg font-semibold tracking-tight">{title}</Dialog.Title>
				<Dialog.Description class="mt-1 break-words text-sm text-muted-foreground">{description}</Dialog.Description>
			</div>
			{@render children()}
		</Dialog.Content>
	</Dialog.Portal>
</Dialog.Root>
