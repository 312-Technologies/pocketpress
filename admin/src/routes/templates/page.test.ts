import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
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
		expect(screen.getByText('Monthly notes')).toBeInTheDocument();
		expect(screen.getByText(/Starts as “Changelog: ”/)).toBeInTheDocument();
	});

	it('creates a template and appends it to the list', async () => {
		const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
			const url = typeof input === 'string' ? input : input.toString();
			const method = (init?.method ?? 'GET').toUpperCase();
			if (method === 'POST' && url.includes('/templates') && !url.includes('create-post')) {
				const body = JSON.parse(String(init?.body));
				expect(body.name).toBe('Release notes');
				return jsonResponse(201, true, {
					template: {
						...CHANGELOG,
						id: 'tmpl-2',
						name: 'Release notes',
						description: '',
						title: 'Release: '
					}
				});
			}
			if (url.includes('/templates')) {
				return jsonResponse(200, true, { templates: [] });
			}
			throw new Error(`Unhandled request: ${method} ${url}`);
		});
		vi.stubGlobal('fetch', fetchMock);

		render(Page);
		await waitFor(() => {
			expect(screen.getByText('Create your first template')).toBeInTheDocument();
		});

		await fireEvent.input(screen.getByLabelText('Name'), { target: { value: 'Release notes' } });
		await fireEvent.input(screen.getByLabelText('Starting title'), {
			target: { value: 'Release: ' }
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Create template' }));

		await waitFor(() => {
			expect(screen.getByText('Release notes')).toBeInTheDocument();
		});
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

	// With no templates the form is the only thing to do, so it is simply
	// there: no button to hunt for and nothing pointing further down the page.
	it('offers the form itself when there are no templates', async () => {
		vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(200, true, { templates: [] })));

		render(Page);

		expect(await screen.findByText('Create your first template')).toBeInTheDocument();
		expect(screen.getByLabelText('Name')).toBeInTheDocument();
		expect(screen.queryByRole('button', { name: 'New template' })).not.toBeInTheDocument();
		expect(screen.queryByRole('button', { name: 'Cancel' })).not.toBeInTheDocument();
	});

	// Once there are templates the form stays out of the way until asked for.
	it('keeps the form closed over an existing list until asked', async () => {
		vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(200, true, { templates: [CHANGELOG] })));

		render(Page);
		await screen.findByText('Changelog');
		expect(screen.queryByLabelText('Name')).not.toBeInTheDocument();

		await fireEvent.click(screen.getByRole('button', { name: 'New template' }));
		expect(await screen.findByLabelText('Name')).toHaveFocus();
		expect(screen.queryByRole('button', { name: 'New template' })).not.toBeInTheDocument();

		await fireEvent.input(screen.getByLabelText('Name'), { target: { value: 'Half typed' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Cancel' }));
		expect(screen.queryByLabelText('Name')).not.toBeInTheDocument();

		// Reopening starts clean rather than restoring what was abandoned.
		await fireEvent.click(screen.getByRole('button', { name: 'New template' }));
		expect(await screen.findByLabelText('Name')).toHaveValue('');
	});

	it('closes the form after creating over an existing list', async () => {
		const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
			const method = (init?.method ?? 'GET').toUpperCase();
			if (method === 'POST') {
				return jsonResponse(201, true, { template: { ...CHANGELOG, id: 'tmpl-2', name: 'Release notes', description: '' } });
			}
			return jsonResponse(200, true, { templates: [CHANGELOG] });
		});
		vi.stubGlobal('fetch', fetchMock);

		render(Page);
		await screen.findByText('Changelog');
		await fireEvent.click(screen.getByRole('button', { name: 'New template' }));
		await fireEvent.input(await screen.findByLabelText('Name'), { target: { value: 'Release notes' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Create template' }));

		expect(await screen.findByText('Release notes')).toBeInTheDocument();
		expect(screen.queryByLabelText('Name')).not.toBeInTheDocument();
		expect(screen.getByRole('button', { name: 'New template' })).toBeInTheDocument();
	});
});
