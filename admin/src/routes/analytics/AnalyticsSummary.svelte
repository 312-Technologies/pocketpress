<script lang="ts">
	import { onMount } from 'svelte';
	import { adminFetch } from '$lib/api';
	import { auth } from '$lib/auth.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import Icon from '$lib/components/ui/icon/Icon.svelte';
	import TrafficChart from './TrafficChart.svelte';
	import { delta, display, metricKeys, metrics, type Config, type Metric, type Report } from './metrics';

	let report = $state<Report>();
	let config = $state<Config>();
	let metric = $state<Metric>('visitors');
	let error = $state(false);
	const owner = $derived(auth.user?.role === 'owner');
	const setup = $derived(owner && config && !config.last_view && !error);
	const top = $derived(report?.panels.content[0]);

	onMount(() => {
		const controller = new AbortController();
		const { signal } = controller;
		let timer: ReturnType<typeof setTimeout>;
		async function refresh() {
			try {
				if (config && document.hidden) return;
				const result = await adminFetch<Config>('/analytics/settings', { signal });
				if (signal.aborted) return;
				if (config?.settings.origin !== result.settings.origin || !result.last_view) report = undefined;
				config = result;
				if (result.last_view) {
					report = await adminFetch<Report>('/analytics/overview?range=7d', { signal });
				}
				error = false;
			} catch {
				if (!signal.aborted) error = true;
			} finally {
				if (!signal.aborted && (config?.settings.enabled || error || !config)) {
					timer = setTimeout(refresh, config && !config.last_view && !error ? 10000 : 60000);
				}
			}
		}
		void refresh();
		return () => { controller.abort(); clearTimeout(timer); };
	});
</script>

<section aria-labelledby="traffic-summary" class="overflow-hidden rounded-lg border border-border bg-card">
	<div class="flex flex-wrap items-center justify-between gap-3 px-4 py-3 compact:py-2.5">
		<div>
			<div class="flex flex-wrap items-center gap-2">
				<h2 id="traffic-summary" class="text-[15px] font-semibold tracking-tight">Analytics</h2>
				{#if config && !config.settings.enabled}
					<span class="rounded-full border border-border px-2 py-0.5 text-[11px] text-muted-foreground">Tracking off</span>
				{:else if report && !error}
					<span class="inline-flex items-center gap-1.5 text-xs tabular-nums" title="Visitors in the last five minutes">
						<span class="size-1.5 rounded-full bg-emerald-500"></span>{report.online} online
					</span>
				{/if}
				{#if report && !error}<span class="text-xs text-muted-foreground">Last 7 days</span>{/if}
			</div>
			{#if error}
				<p class="mt-1 text-[13px] text-muted-foreground" role="status">Unable to load traffic.</p>
			{:else if !config || (config.last_view && !report)}
				<p class="mt-1 text-[13px] text-muted-foreground" role="status">Loading traffic…</p>
			{:else if !config.last_view}
				<p class="mt-1 text-[13px] text-muted-foreground">
					{#if config.settings.enabled}Waiting for your first page view.
					{:else if owner}Connect your blog to see visitors, page views and bounce rate here.
					{:else}The site owner can connect your blog to start tracking visits.{/if}
				</p>
			{/if}
		</div>
		<Button href={setup ? '/analytics?tab=settings' : '/analytics'} variant="outline" size="sm">
			{setup ? (config?.settings.enabled ? 'View setup' : 'Set up Analytics') : 'View analytics'}
			<Icon name="navArrowRight" />
		</Button>
	</div>
	{#if report && !error}
		{#if report.current.views}
			<div class="grid grid-cols-3 divide-x divide-border border-y border-border">
				{#each metricKeys as key}
					{@const change = delta(report, key)}
					<button class="min-w-0 px-2 py-3 text-left transition-colors hover:bg-muted/50 sm:px-4 {metric === key ? 'bg-muted/40 shadow-[inset_0_2px_#3787f6]' : ''}"
						aria-pressed={metric === key} onclick={() => metric = key}>
						<span class="block text-xs text-muted-foreground">{metrics[key]}</span>
						<span class="mt-1 flex flex-wrap items-baseline gap-x-2 tabular-nums">
							<strong class="text-lg font-medium tracking-tight sm:text-xl">{display(report.current, key)}</strong>
							{#if change}<span class="text-[11px] text-muted-foreground">{change}</span>{/if}
						</span>
					</button>
				{/each}
			</div>
			<TrafficChart points={report.points} {metric} hourly={false} compact />
			{#if top}
				<div class="flex items-center gap-3 border-t border-border px-4 py-2.5 text-xs text-muted-foreground">
					<span class="shrink-0">Top content</span>
					<span class="truncate font-medium text-foreground">{top.label}</span>
					<span class="ml-auto shrink-0 tabular-nums">{top.views.toLocaleString()} {top.views === 1 ? 'view' : 'views'}</span>
				</div>
			{/if}
		{:else}
			<p class="border-t border-border px-4 py-4 text-[13px] text-muted-foreground">No views in the last 7 days.</p>
		{/if}
	{/if}
</section>
