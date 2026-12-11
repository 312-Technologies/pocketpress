import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { auth } from '$lib/auth.svelte';
import Page from './+page.svelte';

const OWNER = {
	id: '1',
	name: 'Ada Lovelace',
	email: 'ada@example.com',
	role: 'owner' as const,
	slug: 'ada-lovelace',
	bio: '',
	website: '',
	location: '',
	avatar: '',
	active: true,
	last_login_at: null,
	created_at: '2024-01-01T00:00:00Z'
};

function summary(overrides: Record<string, unknown> = {}) {
	return {
		id: 'post-1',
		title: 'A recent post',
		slug: 'a-recent-post',
		status: 'draft',
		excerpt: '',
		featured: false,
		locale: 'en',
		author: { id: '1', name: 'Ada Lovelace', slug: 'ada-lovelace' },
		categories: [],
		tags: [],
		scheduled_for: null,
		published_at: null,
		created_at: '2024-01-01T00:00:00Z',
		updated_at: '2024-02-01T00:00:00Z',
		...overrides
	};
}

/**
 * One stub for both the health check (reads response.json) and the admin API
 * (reads response.text). The dashboard fires /healthz plus five /posts calls
 * (draft count, scheduled count, published count, archived count, recent list);
 * this routes each by URL.
 */
function dashboardFetch(
	opts: {
		draftTotal?: number;
		scheduledTotal?: number;
		publishedTotal?: number;
		archivedTotal?: number;
		recent?: ReturnType<typeof summary>[];
		health?: { ok: boolean };
		analytics?: 'enabled' | 'off' | 'waiting' | 'error';
	} = {}
) {
	const { draftTotal = 0, scheduledTotal = 0, publishedTotal = 0, archivedTotal = 0, recent = [], health = { ok: true } } = opts;
	return vi.fn(async (input: RequestInfo | URL) => {
		const url = typeof input === 'string' ? input : input.toString();
		if (url === '/healthz') {
			return { ok: health.ok, status: health.ok ? 200 : 503, json: async () => ({ status: 'ok', version: '0.1.0' }) };
		}
		if (url.endsWith('/analytics/settings')) {
			if (opts.analytics === 'error') throw new Error('Unavailable');
			const enabled = opts.analytics === 'enabled' || opts.analytics === 'waiting';
			const config = { settings: { enabled, origin: 'https://example.com' }, last_view: opts.analytics === 'enabled' ? 1000 : 0 };
			return { ok: true, status: 200, text: async () => JSON.stringify(config) };
		}
		if (url.endsWith('/analytics/overview?range=7d')) {
			const current = { visitors: 21, views: 42, sessions: 24, bounces: 6 };
			const points = Array.from({ length: 7 }, (_, i) => ({ ...current, at: i * 86400000 }));
			const panels = { content: [{ label: 'Getting started', views: 19 }] };
			const body = { current, previous: { ...current, views: 21 }, online: 2, points, panels };
			return { ok: true, status: 200, text: async () => JSON.stringify(body) };
		}
		if (url.includes('/posts')) {
			let posts: ReturnType<typeof summary>[] = [];
			let total = 0;
			if (url.includes('status=draft')) {
				total = draftTotal;
			} else if (url.includes('status=scheduled')) {
				total = scheduledTotal;
			} else if (url.includes('status=published')) {
				total = publishedTotal;
			} else if (url.includes('status=archived')) {
				total = archivedTotal;
			} else {
				posts = recent;
				total = recent.length;
			}
			const body = { posts, meta: { page: 1, per_page: 5, total_items: total, total_pages: 1 } };
			return { ok: true, status: 200, text: async () => JSON.stringify(body) };
		}
		throw new Error(`Unhandled request in test: ${url}`);
	});
}

describe('Dashboard page', () => {
	beforeEach(() => {
		auth.user = OWNER;
	});

	afterEach(() => {
		vi.unstubAllGlobals();
		auth.user = null;
	});

	it('offers the owner a direct setup link without collecting views or requesting a report', async () => {
		const requests = dashboardFetch();
		vi.stubGlobal('fetch', requests);
		render(Page);
		expect(await screen.findByText('Tracking off')).toBeInTheDocument();
		expect(screen.getByRole('link', { name: 'Set up Analytics' })).toHaveAttribute('href', '/analytics?tab=settings');
		expect(requests.mock.calls.filter(([url]) => String(url).includes('/analytics/'))).toHaveLength(1);
	});

	it('shows weekly metrics and switches the chart without navigating', async () => {
		// Svelte uses ResizeObserver for the chart's clientWidth binding in browsers.
		vi.stubGlobal('ResizeObserver', class {
			observe() {}
			unobserve() {}
			disconnect() {}
		});
		vi.stubGlobal('fetch', dashboardFetch({ analytics: 'enabled' }));
		render(Page);
		expect(await screen.findByText('2 online')).toBeInTheDocument();
		expect(screen.getByText('Getting started')).toBeInTheDocument();
		expect(screen.getByText('25.0%')).toBeInTheDocument();
		expect(screen.getByText('+100.0%')).toBeInTheDocument();
		expect(screen.getByRole('slider', { name: 'Visitors by day' })).toBeInTheDocument();
		await fireEvent.click(screen.getByRole('button', { name: /Page views/ }));
		expect(screen.getByRole('slider', { name: 'Page views by day' })).toBeInTheDocument();
		expect(screen.getByRole('link', { name: 'View analytics' })).toHaveAttribute('href', '/analytics');
	});

	it('keeps setup owner-only when waiting for the first visit', async () => {
		auth.user = { ...OWNER, role: 'editor' };
		vi.stubGlobal('fetch', dashboardFetch({ analytics: 'waiting' }));
		render(Page);
		expect(await screen.findByText('Waiting for your first page view.')).toBeInTheDocument();
		expect(screen.queryByRole('link', { name: 'View setup' })).not.toBeInTheDocument();
	});

	it('keeps recent posts usable if the analytics request fails', async () => {
		vi.stubGlobal('fetch', dashboardFetch({ analytics: 'error', recent: [summary()] }));
		render(Page);
		expect(await screen.findByText('Unable to load traffic.')).toBeInTheDocument();
		expect(await screen.findByRole('link', { name: 'A recent post' })).toBeInTheDocument();
	});

	it('shows draft, scheduled, published, and archived counts from the posts API', async () => {
		vi.stubGlobal('fetch', dashboardFetch({ draftTotal: 3, scheduledTotal: 2, publishedTotal: 5, archivedTotal: 1 }));

		render(Page);

		await waitFor(() => {
			expect(screen.getByText('Drafts')).toBeInTheDocument();
			expect(screen.getByText('3')).toBeInTheDocument();
		});
		expect(screen.getByText('Scheduled')).toBeInTheDocument();
		expect(screen.getByText('2')).toBeInTheDocument();
		expect(screen.getByText('Published')).toBeInTheDocument();
		expect(screen.getByText('5')).toBeInTheDocument();
		expect(screen.getByText('Archived')).toBeInTheDocument();
		expect(screen.getByText('1')).toBeInTheDocument();
	});

	it('links recently edited posts and pages to their editors', async () => {
		vi.stubGlobal(
			'fetch',
			dashboardFetch({
				recent: [
					summary({ id: 'p-1', title: 'First draft' }),
					summary({ id: 'p-2', title: 'Landing page', kind: 'page' })
				]
			})
		);

		render(Page);

		const link = await screen.findByRole('link', { name: /First draft/ });
		expect(link).toHaveAttribute('href', '/posts/p-1');
		expect(screen.getByRole('link', { name: /Landing page/ })).toHaveAttribute('href', '/pages/p-2');
	});

	it('offers a prominent New post action', () => {
		vi.stubGlobal('fetch', dashboardFetch());

		render(Page);

		expect(screen.getByRole('link', { name: 'New post' })).toHaveAttribute('href', '/posts/new');
	});

	it('queries /healthz and displays API status and version', async () => {
		vi.stubGlobal('fetch', dashboardFetch());

		render(Page);

		await waitFor(() => {
			expect(screen.getByText('ok')).toBeInTheDocument();
		});
		expect(screen.getByText('0.1.0')).toBeInTheDocument();
		expect(fetch).toHaveBeenCalledWith('/healthz');
	});

	it('shows an error state when the API is unreachable', async () => {
		vi.stubGlobal('fetch', dashboardFetch({ health: { ok: false } }));

		render(Page);

		await waitFor(() => {
			expect(screen.getByText(/Unable to reach the API/)).toBeInTheDocument();
		});
	});

	// The signed-in user's name, role badge and Logout button now live in the
	// persistent sidebar (rendered by the root layout, not this page). That
	// coverage moved to src/lib/components/nav/Sidebar.test.ts.
});
