export type Config = {
	settings: { enabled: boolean; origin: string; country_header: boolean };
	last_view: number;
	proxy_configured: boolean;
};
export type Metrics = { views: number; visitors: number; sessions: number; bounces: number };
export type Point = Metrics & { at: number };
export type Entry = { key: string; label: string; views: number; visitors: number; kind?: string };
export const panels = {
	content: 'Top content', path: 'Pages', referrer: 'Referrers', country: 'Countries',
	device: 'Devices', browser: 'Browsers', os: 'Operating systems', kind: 'Content types', language: 'Languages'
};
export type Dimension = keyof typeof panels;
export type Report = { current: Metrics; previous: Metrics; online: number; points: Point[]; panels: Record<Dimension, Entry[]> };
export const metrics = { visitors: 'Visitors', views: 'Page views', bounce: 'Bounce rate' };
export type Metric = keyof typeof metrics;
export const metricKeys = Object.keys(metrics) as Metric[];
export const ranges = [
	{ value: '24h', label: 'Last 24 hours' },
	{ value: '7d', label: 'Last 7 days' },
	{ value: '30d', label: 'Last 30 days' }
];

export function value(m: Metrics, key: Metric) {
	return key === 'bounce' ? (m.sessions ? 100 * m.bounces / m.sessions : 0) : m[key];
}
export function display(m: Metrics, key: Metric) {
	return key === 'bounce' ? (m.sessions ? value(m, key).toFixed(1) + '%' : '—') : m[key].toLocaleString();
}
export function delta(data: Report, key: Metric) {
	const current = value(data.current, key), old = value(data.previous, key);
	if (!data.previous.views || (key !== 'bounce' && !old)) return '';
	const diff = key === 'bounce' ? current - old : 100 * (current - old) / old;
	return (diff > 0 ? '+' : '') + diff.toFixed(1) + (key === 'bounce' ? ' pp' : '%');
}
export function labelFor(key: Dimension, row: Entry) {
	if (key === 'kind') return row.key === 'page' ? 'Pages' : 'Posts';
	if (key === 'country' || key === 'language') {
		try {
			return new Intl.DisplayNames(['en'], { type: key === 'country' ? 'region' : 'language' }).of(row.key) || row.label;
		} catch { /* Unknown country or custom locale. */ }
	}
	return row.label;
}
