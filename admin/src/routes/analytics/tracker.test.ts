import { readFileSync } from 'node:fs';
import { expect, test, vi } from 'vitest';

// Execute the exact script embedded in the Go binary with a separate browser
// environment per test. No network, identifiers or global history changes.
const source = readFileSync('../internal/analytics/analytics.js', 'utf8');

function reader(optOut = false) {
	const document = Object.assign(new EventTarget(), {
		currentScript: { src: 'https://press.example.com/analytics.js', dataset: {} },
		referrer: 'https://search.example.org/results?q=private',
		visibilityState: 'visible',
		readyState: 'complete',
		querySelector: vi.fn()
	});
	const location = new URL('https://reader.example.com/?name=secret');
	const navigate = (_data: unknown, _title: string, url: string) => {
		location.href = new URL(url, location).href;
	};
	const history = { pushState: navigate, replaceState: navigate };
	const fetch = vi.fn(async (_url: URL, _init: RequestInit) => {});
	const events = new EventTarget();
	const load = new Function('window', 'document', 'location', 'history', 'navigator',
		'fetch', 'addEventListener', source);
	const win = {};
	const run = () => load(win, document, location, history, { globalPrivacyControl: optOut },
		fetch, events.addEventListener.bind(events));
	run();
	return { fetch, document, history, events, run };
}

test('tracks visible navigations once, without private parameters or credentials', () => {
	vi.useFakeTimers();
	try {
		const { fetch, document, history, events, run } = reader();
		run();
		vi.advanceTimersByTime(100);
		const [url, options] = fetch.mock.calls[0];
		expect(url.href).toBe('https://press.example.com/api/v1/analytics/collect');
		expect(options).toMatchObject({ method: 'POST', credentials: 'omit', referrerPolicy: 'origin' });
		expect(JSON.parse(String(options.body))).toMatchObject({ path: '/', referrer: 'search.example.org' });
		expect(options.body).not.toMatch(/secret|private/);
		document.querySelector.mockImplementation((q) => q === '[data-pp-content-id]' ? { dataset: { ppContentId: 'post-id' } } : null);
		history.pushState({}, '', '/story/');
		vi.advanceTimersByTime(100);
		history.replaceState({}, '', '/story?utm_source=x#start');
		events.dispatchEvent(new Event('popstate'));
		vi.advanceTimersByTime(100);
		expect(fetch).toHaveBeenCalledTimes(2);
		expect(JSON.parse(String(fetch.mock.calls[1][1].body))).toMatchObject({ path: '/story', content_id: 'post-id', referrer: '' });
		for (const url of ['/login', '/preview/post', '/another?preview_token=x']) {
			history.pushState({}, '', url);
			vi.advanceTimersByTime(100);
		}
		expect(fetch).toHaveBeenCalledTimes(2);
	} finally { vi.useRealTimers(); }
});

test('respects global privacy control', () => {
	vi.useFakeTimers();
	try {
		const { fetch, history } = reader(true);
		history.pushState({}, '', '/story');
		vi.advanceTimersByTime(100);
		expect(fetch).not.toHaveBeenCalled();
	} finally { vi.useRealTimers(); }
});
