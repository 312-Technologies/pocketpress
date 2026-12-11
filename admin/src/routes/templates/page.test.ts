import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { auth } from '$lib/auth.svelte';
import Page from './+page.svelte';

const OWNER = {
	id: 'owner-1',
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

function jsonResponse(status: number, ok: boolean, body: unknown) {
	return { ok, status, text: async () => JSON.stringify(body) };
}

const CHANGELOG = {
	id: 'tmpl-1',
	name: 'Changelog',
	description: 'Monthly notes',
	title: 'Changelog: ',
	excerpt: '',
	content_json: '{}',
	content_html: '',
	cover_image: null,
	categories: [],
	tags: [],
	featured: false,
	seo_title: '',
	seo_description: '',
	canonical_url: '',
	og_image: null,
	locale: 'en',
	created_by: 'owner-1',
	created_at: '2024-01-01T00:00:00Z',
	updated_at: '2024-01-01T00:00:00Z'
};

vi.mock('$app/navigation', () => ({
	goto: vi.fn()
}));

describe('Templates page', () => {
	beforeEach(() => {
		auth.user = OWNER;
	});

	afterEach(() => {
		vi.unstubAllGlobals();
		auth.user = null;
	});

	it('renders existing templates', async () => {
		vi.stubGlobal(
			'fetch',
			vi.fn().mockResolvedValue(jsonResponse(200, true, { templates: [CHANGELOG] }))
		);

		render(Page);

		await waitFor(() => {
			expect(screen.getByText('Changelog')).toBeInTheDocument();
		});
		expect(screen.getByRole('link', { name: 'Changelog' })).toHaveAttribute('href', '/templates/post/tmpl-1');
		expect(screen.getByText('Monthly notes')).toBeInTheDocument();
		expect(screen.getByText(/Starts as “Changelog: ”/)).toBeInTheDocument();
	});

	it('uses a template and navigates to the new draft', async () => {
		const { goto } = await import('$app/navigation');
		const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
			const url = typeof input === 'string' ? input : input.toString();
			const method = (init?.method ?? 'GET').toUpperCase();
			if (method === 'POST' && url.includes('/create-post')) {
				return jsonResponse(201, true, {
					post: { id: 'post-99', title: 'Changelog: ', status: 'draft' }
				});
			}
			if (url.includes('/templates')) {
				return jsonResponse(200, true, { templates: [CHANGELOG] });
			}
			throw new Error(`Unhandled request: ${method} ${url}`);
		});
		vi.stubGlobal('fetch', fetchMock);

		render(Page);
		await waitFor(() => {
			expect(screen.getByText('Changelog')).toBeInTheDocument();
		});

		await fireEvent.click(screen.getByRole('button', { name: 'Create draft' }));

		await waitFor(() => {
			expect(goto).toHaveBeenCalledWith('/posts/post-99');
		});
	});


	it.each([[], [CHANGELOG]].map(templates => ({ templates })))('offers both editors from New template', async ({ templates }) => {
		vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(200, true, { templates })));
		render(Page);
		await fireEvent.click(screen.getByRole('button', { name: 'New template' }));
		const dialog = within(await screen.findByRole('dialog'));
		expect(dialog.getByRole('link', { name: 'Post' })).toHaveAttribute('href', '/templates/post/new');
		expect(dialog.getByRole('link', { name: 'Page' })).toHaveAttribute('href', '/templates/page/new');
		await fireEvent.click(dialog.getByRole('button', { name: 'Cancel' }));
		await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
		expect(fetch).toHaveBeenCalledTimes(1);
	});

	it('opens a page template and its drafts in Pages', async () => {
		const { goto } = await import('$app/navigation');
		vi.stubGlobal('fetch', vi.fn().mockResolvedValueOnce(jsonResponse(200, true, {
			templates: [{ ...CHANGELOG, kind: 'page' }]
		})).mockResolvedValueOnce(jsonResponse(201, true, { post: { id: 'page-1' } })));
		render(Page);
		expect(await screen.findByRole('link', { name: 'Edit template' })).toHaveAttribute('href', '/templates/page/tmpl-1');
		await fireEvent.click(screen.getByRole('button', { name: 'Create draft' }));
		await waitFor(() => expect(goto).toHaveBeenCalledWith('/pages/page-1'));
	});
});
