<script lang="ts">
	import { onMount } from 'svelte';
	import { adminFetch } from '$lib/api';
	import { auth } from '$lib/auth.svelte';
	import { Button } from '$lib/components/ui/button/index.js';
	import Select from '$lib/components/ui/select/select.svelte';
	import Icon from '$lib/components/ui/icon/Icon.svelte';
	import { languageFlag } from '$lib/language-flag';
	import TrafficChart from './TrafficChart.svelte';
	import Setup from './Setup.svelte';
	import { display, delta, labelFor, metrics, metricKeys, ranges, panels,
		type Metric, type Dimension, type Config, type Entry, type Report } from './metrics';

	let config = $state<Config>();
	let data = $state<Report>();
	let online = $state(0);
	let error = $state('');
	let loading = $state(true);
	let range = $state('7d');
	let tab = $state('Overview');
	let metric = $state<Metric>('visitors');
	let expanded = $state<Dimension[]>([]);
	let filters = $state<Partial<Record<Dimension, Entry>>>({});
	const owner = $derived(auth.user?.role === 'owner');
	const selected = $derived(Object.keys(filters) as Dimension[]);
	const visible = $derived<Dimension[]>(tab === 'Content' ? ['content','kind','path','language'] : ['path','referrer','content','country','device','browser','os','language']);
	const query = $derived.by(() => {
		const q = new URLSearchParams({ range });
		for (const key of selected) q.set(key, filters[key]!.key);
		return q.toString();
	});
	let retry = $state(0);
	async function loadConfig() {
		error = '';
		try { config = await adminFetch<Config>('/analytics/settings'); }
		catch (e) { error = e instanceof Error ? e.message : 'Unable to load Analytics.'; }
		finally { loading = false; }
	}
	onMount(() => {
		if (owner && new URLSearchParams(window.location.search).get('tab') === 'settings') tab = 'Settings';
		void loadConfig();
	});

	$effect(() => {
		if (!config?.settings.enabled || config.last_view) return;
		const origin = config.settings.origin;
		const timer = setInterval(async () => {
			if (document.hidden) return;
			try {
				const result = await adminFetch<Config>('/analytics/settings');
				if (config?.settings.enabled && config.settings.origin === origin && result.last_view) config = result;
			} catch { /* Retry on the next tick. */ }
		}, 5000);
		return () => clearInterval(timer);
	});

	$effect(() => {
		if (!config?.last_view || tab === 'Settings') return;
		const params = query;
		const controller = new AbortController();
		const signal = controller.signal;
		const enabled = config.settings.enabled;
		void retry;
		loading = true;
		error = '';
		let pending = false;
		async function refresh(full: boolean) {
			if (pending || signal.aborted) return;
			pending = true;
			try {
				if (full) {
					const result = await adminFetch<Report>('/analytics/overview?' + params, { signal });
					if (!signal.aborted) { data = result; online = result.online; error = ''; }
				} else {
					const result = await adminFetch<{online: number}>('/analytics/realtime?' + params, { signal });
					if (!signal.aborted) online = result.online;
				}
			} catch (e) {
				if (!signal.aborted && full) error = e instanceof Error ? e.message : 'Unable to load traffic.';
			} finally {
				pending = false;
				if (!signal.aborted && full) loading = false;
			}
		}
		void refresh(true);
		let ticks = 0;
		const timer = enabled ? setInterval(() => { if (!document.hidden) void refresh(++ticks % 4 === 0); }, 15000) : undefined;
		return () => { controller.abort(); clearInterval(timer); };
	});
	function apply(key: Dimension, entry: Entry) {
		if (filters[key]?.key === entry.key) delete filters[key];
		else filters[key] = entry;
		expanded = [];
		window.scrollTo({top: 0, behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'instant' : 'smooth'});
	}
	function entries(key: Dimension) {
		const rows = data?.panels[key] ?? [];
		return metric === 'visitors' ? [...rows].sort((a,b) => b.visitors - a.visitors) : rows;
	}
	const countKey = $derived(metric === 'visitors' ? 'visitors' : 'views');
</script>

<header class="mb-5 flex flex-wrap items-center justify-between gap-3">
	<div class="flex flex-wrap items-center gap-3">
		<h1 class="pp-page-title">Analytics</h1>
		{#if config?.settings.enabled}
			<span class="flex items-center gap-1.5 rounded-full border border-border px-2.5 py-1 text-xs tabular-nums" title="Visitors with a page view in the last five minutes">
				<span class="size-1.5 rounded-full bg-emerald-500"></span>{tab === 'Settings' ? 'Enabled' : online + ' online'}
			</span>
		{:else if config}<span class="rounded-full border border-border px-2.5 py-1 text-xs text-muted-foreground">Tracking off</span>{/if}
	</div>
	{#if tab !== 'Settings' && config?.last_view}
		<div class="flex items-center gap-3">
			<span class="hidden text-[13px] text-muted-foreground sm:inline">{config.settings.origin.replace(/^https?:\/\//,'')}</span>
			<Select label="Date range" items={ranges} value={range} onValueChange={v => {if (v) range = v;}} />
		</div>
	{/if}
</header>

<nav aria-label="Analytics sections" class="mb-5 flex gap-5 border-b border-border">
	{#each owner ? ['Overview','Content','Settings'] : ['Overview','Content'] as item}
		<button class="-mb-px border-b-2 px-0.5 pb-3 text-[13px] transition-colors {tab === item ? 'border-foreground font-semibold' : 'border-transparent text-muted-foreground hover:text-foreground'}"
			aria-current={tab === item ? 'page' : undefined} onclick={() => { tab = item; expanded = []; error = ''; }}>{item}</button>
	{/each}
</nav>

{#if error}
	<div class="flex items-center gap-3 text-sm text-destructive" role="alert">{error}
		<Button onclick={() => { if (!config) void loadConfig(); else retry++; }}>Retry</Button>
	</div>
{:else if !config}
	<p class="text-sm text-muted-foreground" role="status">Loading analytics…</p>
{:else if tab === 'Settings' && owner}
	<Setup {config} saved={result => { config = result; filters = {}; data = undefined; online = 0; }} />
{:else if !config.last_view}
	<section class="relative isolate overflow-hidden rounded-xl border border-border bg-card px-5 pt-14 pb-32 text-center sm:pt-20 sm:pb-40">
		<div class="mx-auto max-w-md">
			<h2 class="text-2xl font-semibold tracking-tight">{config.settings.enabled ? 'Waiting for your first page view' : tab === 'Content' ? 'See which stories get read' : 'Get to know your readers'}</h2>
			<p class="mx-auto mt-2 max-w-sm text-sm leading-relaxed text-muted-foreground">
				{#if !owner}Your site owner can connect the blog in Analytics settings.
				{:else if config.settings.enabled}Add the script to {config.settings.origin} and open a public page. This dashboard will update automatically.
				{:else if tab === 'Content'}Connect your site to compare posts, pages and languages using real visits.
				{:else}See which pages people visit and how they find your blog. Connect your site with one small script.{/if}
			</p>
			{#if owner}
				<Button class="mt-5" variant="primary" onclick={() => tab = 'Settings'}>{config.settings.enabled ? 'View setup' : 'Set up Analytics'}<Icon name="navArrowRight" /></Button>
			{/if}
		</div>
		<svg class="pointer-events-none absolute inset-x-0 bottom-0 -z-10 h-28 w-full sm:h-36" viewBox="0 0 1000 140" preserveAspectRatio="none" aria-hidden="true">
			<defs><linearGradient id="wash" x1="0" x2="0" y1="0" y2="1"><stop stop-color="#3787f6" stop-opacity=".15"/><stop offset="1" stop-color="#3787f6" stop-opacity="0"/></linearGradient></defs>
			<path d="M0 94H1000M0 54H1000M0 14H1000" stroke="currentColor" stroke-opacity=".09" stroke-dasharray="4 5"/>
			<path d="M0 98 Q70 103 120 79 T240 80 T370 66 T510 74 T650 55 T755 60 T880 36 T1000 21 V140 H0Z" fill="url(#wash)"/>
			<path d="M0 98 Q70 103 120 79 T240 80 T370 66 T510 74 T650 55 T755 60 T880 36 T1000 21" fill="none" stroke="#3787f6" stroke-opacity=".65" stroke-width="1.5" vector-effect="non-scaling-stroke"/>
		</svg>
	</section>
{:else}
	{#if selected.length}
		<div class="mb-4 flex flex-wrap items-center gap-2">
			{#each selected as key}
				<button class="flex max-w-full items-center gap-2 rounded-full border border-border bg-card px-3 py-1 text-xs hover:bg-muted" onclick={() => delete filters[key]}>
					<span class="truncate">{panels[key]} · {labelFor(key,filters[key]!)}</span><span aria-hidden="true">×</span>
				</button>
			{/each}
			<Button variant="ghost" size="sm" onclick={() => filters = {}}>Clear filters</Button>
		</div>
	{/if}
	{#if data}
		<div class="space-y-4 transition-opacity {loading ? 'opacity-60' : ''}" aria-busy={loading}>
			<section class="overflow-hidden rounded-xl border border-border bg-card">
				<div class="grid grid-cols-3 divide-x divide-border border-b border-border">
					{#each metricKeys as key}
						{@const change = delta(data,key)}
						<button class="min-w-0 border-t-2 px-2 py-4 text-left transition-colors hover:bg-muted/40 sm:px-6 {metric === key ? 'border-[#3787f6] bg-muted/30' : 'border-transparent'}" aria-pressed={metric === key} onclick={() => metric = key}>
							<span class="block text-xs text-muted-foreground sm:text-[13px]">{metrics[key]}</span>
							<span class="mt-1 flex flex-wrap items-baseline gap-x-3 gap-y-1">
								<strong class="text-xl font-semibold tracking-tight tabular-nums sm:text-3xl">{display(data.current,key)}</strong>
								{#if change}<span class="text-xs tabular-nums {change.startsWith('+') !== (key === 'bounce') ? 'text-emerald-600 dark:text-emerald-400' : 'text-muted-foreground'}">{change}</span>{/if}
							</span>
						</button>
					{/each}
				</div>
				{#if data.current.views}
					<TrafficChart points={data.points} {metric} hourly={range === '24h'} />
				{:else}<p class="py-24 text-center text-sm text-muted-foreground">No views match this period and selection.</p>{/if}
			</section>
			<div class="grid gap-4 lg:grid-cols-2">
				{#each visible as key (key)}
					{@const rows = entries(key)}
					<section class="flex min-w-0 flex-col overflow-hidden rounded-xl border border-border bg-card {tab === 'Content' && key === 'content' ? 'lg:col-span-2' : ''}">
						<header class="flex items-center justify-between gap-2 border-b border-border px-4 py-3">
							<h2 class="text-sm font-semibold">{panels[key]}</h2>
							<span class="text-xs text-muted-foreground">{metrics[countKey]}</span>
						</header>
						<div class="space-y-1 p-2">
							{#each rows.slice(0,expanded.includes(key) ? rows.length : 6) as row (row.key)}
								<button class="group relative flex w-full items-center gap-2 rounded-md px-2 py-2 text-left text-[13px] hover:bg-muted" aria-pressed={filters[key]?.key === row.key} onclick={() => apply(key,row)}>
									<span class="absolute inset-y-0 left-0 rounded-md bg-foreground/5 transition-[width] group-hover:bg-foreground/10" style:width={row[countKey] / rows[0][countKey] * 100 + '%'}></span>
									{#if key === 'country' && row.key !== 'Unknown'}<img src={languageFlag('und-' + row.key)} alt="" class="size-4" />{/if}
									{#if row.kind}<Icon name={row.kind === 'page' ? 'page' : 'journal'} class="text-muted-foreground" />{/if}
									<span class="relative flex-1 truncate">{labelFor(key,row)}</span>
									<span class="relative font-medium tabular-nums">{row[countKey].toLocaleString()}</span>
								</button>
							{:else}
								<p class="px-2 py-6 text-[13px] text-muted-foreground">{key === 'content' ? 'No matching published posts or pages.' : 'No data yet.'}</p>
							{/each}
						</div>
						{#if rows.length > 6}
							<button class="mt-auto border-t border-border py-2.5 text-xs text-muted-foreground hover:text-foreground" onclick={() => expanded = expanded.includes(key) ? expanded.filter(k=>k!==key) : [...expanded,key]}>{expanded.includes(key) ? 'Show less' : 'Show more'}</button>
						{/if}
					</section>
				{/each}
			</div>
			<p class="text-xs leading-relaxed text-muted-foreground">Visitors are estimated daily. A session ends after 30 minutes of inactivity or at midnight UTC. Bounce rate counts sessions with one page view.</p>
		</div>
	{:else}<p role="status" class="text-sm text-muted-foreground">Loading traffic…</p>{/if}
{/if}
