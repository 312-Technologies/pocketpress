<script lang="ts">
	import type { Snippet } from 'svelte';
	import { Popover } from 'bits-ui';
	import { Label } from '$lib/components/ui/label/index.js';

	let { label, control, hint, hintId, info, example, children }: {
		label: string;
		control?: string;
		hint?: string;
		hintId?: string;
		info?: string;
		example?: string;
		children: Snippet;
	} = $props();
</script>

<div class="grid min-w-0 items-center gap-2 px-4 py-3.5 @min-[32rem]:grid-cols-[minmax(9rem,0.85fr)_minmax(0,1.4fr)] @min-[32rem]:gap-6 compact:px-3 compact:py-2.5">
	<div class="min-w-0">
		<div class="flex items-center gap-1">
			{#if control}
				<Label for={control} class="font-medium text-foreground">{label}</Label>
			{:else}
				<span class="text-[13px] font-medium leading-5 text-foreground">{label}</span>
			{/if}
			{#if info}
				<Popover.Root>
					<Popover.Trigger type="button" class="inline-flex size-6 shrink-0 items-center justify-center rounded-full text-muted-foreground transition-colors hover:bg-accent hover:text-foreground focus-visible:outline-2 focus-visible:outline-ring data-[state=open]:bg-accent data-[state=open]:text-foreground">
						<span class="sr-only">About {label}</span>
						<svg aria-hidden="true" width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round">
							<circle cx="12" cy="12" r="9" />
							<path d="M12 11v5m0-9v.4" />
						</svg>
					</Popover.Trigger>
					<Popover.Portal>
						<Popover.Content align="start" sideOffset={5} collisionPadding={12} role="dialog" aria-label={label + ' help'}
							class="z-60 max-h-[var(--bits-popover-content-available-height)] w-[min(20rem,calc(100vw-1.5rem))] overflow-auto rounded-lg border border-border bg-popover p-4 text-popover-foreground shadow-lg">
							<div class="flex items-center justify-between gap-2">
								<h3 class="text-sm font-medium">{label}</h3>
								<Popover.Close type="button" aria-label="Close help" class="-mr-1 inline-flex size-6 shrink-0 items-center justify-center rounded-md text-muted-foreground hover:bg-accent hover:text-foreground focus-visible:outline-2 focus-visible:outline-ring">
									<svg aria-hidden="true" width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"><path d="m3 3 10 10M13 3 3 13" /></svg>
								</Popover.Close>
							</div>
							<p class="mt-1.5 text-[13px] leading-relaxed text-muted-foreground">{info}</p>
							{#if example}
								<code class="mt-3 block rounded-md border border-border bg-muted/50 px-2.5 py-2 text-xs leading-relaxed whitespace-pre-wrap [overflow-wrap:anywhere]">{example}</code>
							{/if}
						</Popover.Content>
					</Popover.Portal>
				</Popover.Root>
			{/if}
		</div>
		{#if hint}<p id={hintId} class="mt-1 text-xs leading-relaxed text-muted-foreground">{hint}</p>{/if}
	</div>
	<div class="min-w-0 space-y-1.5">
		{@render children()}
	</div>
</div>
