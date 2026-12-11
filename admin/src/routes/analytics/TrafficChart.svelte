<script lang="ts">
	import { display, value, metrics, type Metric, type Point } from './metrics';
	let { points, metric, hourly, compact = false }: { points: Point[]; metric: Metric; hourly: boolean; compact?: boolean } = $props();
	const gradient = $props.id();
	let hover = $state<number | null>(null);
	let width = $state(600);
	const values = $derived(points.map(p => value(p, metric)));
	const peak = $derived(Math.max(...values, 1));
	const unit = $derived(10 ** Math.floor(Math.log10(peak / 4)));
	const ceiling = $derived(metric === 'bounce' ? 100 : Math.max(4, Math.ceil(peak / 4 / unit) * unit * 4));
	const x = (i: number) => i * 100 / Math.max(1, points.length - 1);
	const y = (i: number) => 100 - values[i] * 100 / ceiling;
	const line = $derived(points.map((_, i) => (i ? 'L' : 'M') + x(i) * 10 + ',' + y(i) * 2).join(' '));
	const selected = $derived(hover == null ? null : Math.min(hover, points.length - 1));
	const tick = $derived(Math.ceil(points.length / (width < 500 ? 4 : 8)));
	function date(at: number, full = false) {
		const day: Intl.DateTimeFormatOptions = { month: 'short', day: 'numeric' };
		const hour: Intl.DateTimeFormatOptions = { hour: '2-digit', minute: '2-digit', hourCycle: 'h23' };
		return new Intl.DateTimeFormat('en', { timeZone: 'UTC', ...(hourly && !full ? {} : day), ...(hourly ? hour : {}) }).format(at);
	}
</script>

<div class={compact ? 'px-4 pt-5 pb-3' : 'px-5 pt-8 pb-4 sm:px-7'}>
	<div bind:clientWidth={width} class="relative mr-2 ml-10 text-[11px] text-muted-foreground tabular-nums {compact ? 'h-24 sm:h-28' : 'h-48 sm:h-56'}">
		{#each (compact ? [4,2,0] : [4,3,2,1,0]) as level}
			<div class="pointer-events-none absolute w-full border-t border-dashed border-border" style:bottom={level * 25 + '%'}>
				<span class="absolute right-full -translate-y-1/2 pr-3">{(level * ceiling / 4).toLocaleString('en', { notation: 'compact' })}{metric === 'bounce' ? '%' : ''}</span>
			</div>
		{/each}
		{#key metric}
			<svg class="absolute inset-0 size-full motion-safe:animate-in motion-safe:fade-in" aria-hidden="true" viewBox="0 0 1000 200" preserveAspectRatio="none">
				<defs><linearGradient id={gradient} x1="0" x2="0" y1="0" y2="1">
					<stop stop-color="#3787f6" stop-opacity=".24" /><stop offset="1" stop-color="#3787f6" stop-opacity=".015" />
				</linearGradient></defs>
				<path d={line + ' L1000,200 L0,200 Z'} fill={'url(#' + gradient + ')'} />
				<path d={line} fill="none" stroke="#3787f6" stroke-linejoin="round" stroke-width="2" vector-effect="non-scaling-stroke" />
			</svg>
		{/key}
		{#each points as p, i}
			{#if (i % tick === 0 && i < points.length - tick) || i === points.length - 1}
				<span class="absolute top-full mt-2 whitespace-nowrap {i === points.length - 1 ? '-translate-x-full' : i ? '-translate-x-1/2' : ''}"  style:left={x(i) + '%'}>{date(p.at)}</span>
			{/if}
		{/each}
		<input class="absolute inset-0 m-0 size-full cursor-crosshair opacity-0" type="range" min="0" max={points.length - 1} value={selected ?? points.length - 1}
			aria-label={metrics[metric] + ' by ' + (hourly ? 'hour' : 'day')}
			aria-valuetext={selected === null ? undefined : date(points[selected].at, true) + ' UTC · ' + display(points[selected], metric)}
			onpointermove={e => { const rect = e.currentTarget.getBoundingClientRect(); hover = Math.max(0, Math.round((e.clientX - rect.left) / rect.width * (points.length - 1))); }}
			onpointerleave={() => hover = null} onfocus={() => hover ??= points.length - 1} onblur={() => hover = null}
			oninput={e => hover = e.currentTarget.valueAsNumber} />
		{#if selected !== null && points[selected]}
			<div class="pointer-events-none absolute inset-y-0 border-l border-foreground/30" style:left={x(selected) + '%'}>
				<span class="absolute size-3 -translate-1/2 rounded-full border-2 border-card bg-[#3787f6]" style:top={y(selected) + '%'}></span>
				<div class="absolute top-2 rounded-md border border-border bg-popover px-3 py-2 whitespace-nowrap shadow-md" class:right-2={x(selected) > 50} class:left-2={x(selected) <= 50}>
					{date(points[selected].at, true)} UTC
					<p class="mt-1 text-[13px] text-foreground">{metrics[metric]} <strong class="ml-2">{display(points[selected], metric)}</strong></p>
				</div>
			</div>
		{/if}
	</div>
	<div class="text-right text-[11px] text-muted-foreground {compact ? 'mt-8' : 'mt-9'}">{compact ? 'UTC · Compared with previous 7 days' : 'UTC · Compared with the previous period'}</div>
</div>
