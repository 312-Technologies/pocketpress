import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';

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

const EDITOR = {
	id: 'editor-1',
	name: 'Grace Hopper',
	email: 'grace@example.com',
	role: 'editor' as const,
	slug: 'ada-lovelace',
	bio: '',
	website: '',
	location: '',
	avatar: '',
	active: true,
	last_login_at: null,
	created_at: '2024-01-01T00:00:00Z'
};

const KEY_A = {
	id: 'ak-1',
	name: 'CI reader',
	prefix: 'ppkey_abc123',
	scopes: ['content:read'],
	expires_at: null,
	last_used_at: null,
	revoked_at: null,
	created_at: '2026-08-01T00:00:00Z'
};

function jsonResponse(status: number, ok: boolean, body: unknown) {
	return { ok, status, text: async () => JSON.stringify(body) };
}

function routedFetch(overrides: {
	list?: () => ReturnType<typeof jsonResponse>;
	create?: () => ReturnType<typeof jsonResponse>;
	revoke?: () => ReturnType<typeof jsonResponse>;
	del?: () => ReturnType<typeof jsonResponse>;
}) {
	return vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
		const url = typeof input === 'string' ? input : input.toString();
		const method = (init?.method ?? 'GET').toUpperCase();
		if (method === 'POST' && url.includes('/revoke')) {
			return (
				overrides.revoke ??
				(() =>
					jsonResponse(200, true, {
						api_key: { ...KEY_A, revoked_at: '2026-08-02T00:00:00Z' }
					}))
			)();
		}
		if (method === 'DELETE') {
			return (overrides.del ?? (() => jsonResponse(204, true, null)))();
		}
		if (method === 'POST' && url.endsWith('/api-keys')) {
			return (
				overrides.create ??
				(() =>
					jsonResponse(201, true, {
						api_key: KEY_A,
						key: 'ppkey_abc123_secret_only_once'
					}))
			)();
		}
		if (method === 'GET' && url.includes('/api-keys')) {
			return (overrides.list ?? (() => jsonResponse(200, true, { api_keys: [KEY_A] })))();
		}
		return jsonResponse(404, false, { error: { code: 'not_found', message: 'missing', details: null } });
	});
}

async function openCreate() {
	const trigger = screen.getByRole('button', { name: 'Create API key' });
	await waitFor(() => expect(trigger).toBeEnabled());
	await fireEvent.click(trigger);
	return screen.findByRole('dialog', { name: 'Create API key' });
}

describe('/settings/api-keys', () => {
	afterEach(() => {
		auth.user = null;
		vi.unstubAllGlobals();
		vi.restoreAllMocks();
	});

	it('blocks editors with a friendly no-access state and never calls the API', async () => {
		auth.user = EDITOR;
		const fetchMock = routedFetch({});
		vi.stubGlobal('fetch', fetchMock);
		render(Page);
		expect(screen.getByText('Only the site owner can manage API keys.')).toBeInTheDocument();
		expect(fetchMock).not.toHaveBeenCalled();
	});

	it('lists keys for owners and shows the raw key only after create', async () => {
		auth.user = OWNER;
		const fetchMock = routedFetch({
			list: () => jsonResponse(200, true, { api_keys: [] })
		});
		vi.stubGlobal('fetch', fetchMock);
		render(Page);

		await waitFor(() => {
			expect(screen.getByText('No API keys yet')).toBeInTheDocument();
		});

		expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
		expect(screen.queryByLabelText('Name')).not.toBeInTheDocument();
		const writeText = vi.fn().mockResolvedValue(undefined);
		vi.stubGlobal('navigator', Object.create(navigator, { clipboard: { value: { writeText } } }));
		await openCreate();
		await fireEvent.input(screen.getByLabelText('Name'), { target: { value: 'CI reader' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Create key' }));

		await waitFor(() => {
			expect(screen.getByText('Copy your API key')).toBeInTheDocument();
			expect(screen.getByText('ppkey_abc123_secret_only_once')).toBeInTheDocument();
		});
		const created = fetchMock.mock.calls.find(([, init]) => init?.method === 'POST');
		expect(JSON.parse(String(created?.[1]?.body))).not.toHaveProperty('expires_at');
		await fireEvent.click(screen.getByRole('button', { name: 'Copy key' }));
		expect(writeText).toHaveBeenCalledWith('ppkey_abc123_secret_only_once');
		await fireEvent.click(screen.getByRole('button', { name: 'Done' }));
		await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
		expect(screen.getByText('CI reader')).toBeInTheDocument();
		expect(screen.queryByText('ppkey_abc123_secret_only_once')).not.toBeInTheDocument();
		await openCreate();
		expect(screen.getByLabelText('Name')).toHaveValue('');
		expect(screen.queryByText('ppkey_abc123_secret_only_once')).not.toBeInTheDocument();
	});

	it('defaults to read-only and lets an owner customize Publisher without granting delete', async () => {
		auth.user = OWNER;
		const permissions = [
			'content:read', 'draft:read', 'draft:write', 'media:read', 'media:write',
			'taxonomy:read', 'templates:read', 'content:publish', 'content:delete'
		].map((scope) => ({ scope, label: scope, group: 'Posts & pages', description: '' }));
		const fetchMock = routedFetch({
			list: () => jsonResponse(200, true, { api_keys: [], permissions })
		});
		vi.stubGlobal('fetch', fetchMock);
		render(Page);
		await openCreate();
		await fireEvent.click(screen.getByText('Customize permissions'));
		await fireEvent.click(screen.getByText('Posts & pages'));
		const publisher = screen.getByRole('button', { name: 'Publisher' });
		await waitFor(() => expect(publisher).toBeEnabled());
		expect(screen.getAllByRole('checkbox', { checked: true })).toHaveLength(1);
		await fireEvent.click(publisher);
		expect(screen.getByRole('checkbox', { name: /content:publish/ })).toBeChecked();
		expect(screen.getByRole('checkbox', { name: /content:delete/ })).not.toBeChecked();
		await fireEvent.click(screen.getByRole('checkbox', { name: /media:read/ }));
		await fireEvent.input(screen.getByLabelText('Name'), { target: { value: 'Automation' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Create key' }));
		await screen.findByText('Copy your API key');
		const request = fetchMock.mock.calls.find(([, init]) => init?.method === 'POST');
		const { scopes } = JSON.parse(String(request?.[1]?.body));
		expect(scopes).toEqual(expect.arrayContaining(['draft:write', 'content:publish']));
		expect(scopes).not.toContain('media:read');
		expect(scopes).not.toContain('media:write');
		expect(scopes).not.toContain('content:delete');
		expect(screen.queryByLabelText('Name')).not.toBeInTheDocument();
	});

	it('offers duration presets and starts the chosen duration when submitted', async () => {
		auth.user = OWNER;
		const fetchMock = routedFetch({list: () => jsonResponse(200, true, { api_keys: [] })});
		vi.stubGlobal('fetch', fetchMock);
		render(Page);
		await openCreate();
		await fireEvent.input(screen.getByLabelText('Name'), { target: { value: 'Weekly' } });
		await fireEvent.keyDown(screen.getByRole('button', { name: 'Expiration' }), { key: 'ArrowDown' });
		const options = await screen.findAllByRole('option');
		expect(options.map(o => o.textContent?.trim())).toEqual(['1 day','7 days','30 days','3 months','6 months','1 year','Never']);
		await fireEvent.pointerUp(screen.getByRole('option', { name: '7 days' }), { pointerType: 'mouse' });
		const start = Date.now();
		await fireEvent.click(screen.getByRole('button', {name: 'Create key'}));
		await screen.findByText('Copy your API key');
		const created = fetchMock.mock.calls.find(([, init]) => init?.method === 'POST');
		const expires = Date.parse(JSON.parse(String(created?.[1]?.body)).expires_at);
		expect(expires).toBeGreaterThanOrEqual(start + 7 * 86_400_000);
		expect(expires).toBeLessThanOrEqual(Date.now() + 7 * 86_400_000);
	});

	it('clears unsaved names, expiration and sensitive grants when cancelled', async () => {
		auth.user = OWNER;
		const permissions = [
			{ scope: 'content:read', label: 'Read posts', group: 'Content', operations: [] },
			{ scope: 'keys:create', label: 'Issue keys', group: 'Administration', operations: ['POST api-keys'] }
		];
		const fetchMock = routedFetch({list: () => jsonResponse(200, true, { api_keys: [], permissions })});
		vi.stubGlobal('fetch', fetchMock);
		render(Page);
		await openCreate();
		await fireEvent.input(screen.getByLabelText('Name'), { target: { value: 'Discard' } });
		await fireEvent.keyDown(screen.getByRole('button', { name: 'Expiration' }), { key: 'ArrowDown' });
		await fireEvent.pointerUp(await screen.findByRole('option', {name:'1 year'}), {pointerType:'mouse'});
		expect(screen.getByRole('button', { name: 'Expiration' })).toHaveTextContent('1 year');
		await fireEvent.click(screen.getByText('Customize permissions'));
		await fireEvent.click(screen.getByText('Administration'));
		await fireEvent.click(screen.getByRole('checkbox', {name: /Issue keys/}));
		expect(screen.getByText(/Sensitive access selected/)).toBeInTheDocument();
		await fireEvent.click(screen.getByRole('button', {name: 'Cancel'}));
		await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
		await openCreate();
		expect(screen.getByLabelText('Name')).toHaveValue('');
		expect(screen.getByRole('button', { name: 'Expiration' })).toHaveTextContent('Never');
		expect(screen.getByRole('button', { name: 'Reader' })).toHaveAttribute('aria-pressed', 'true');
		expect(screen.queryByText(/Sensitive access selected/)).not.toBeInTheDocument();
		expect(fetchMock).toHaveBeenCalledTimes(1);
	});

	it('keeps form data inside the dialog after validation failures', async () => {
		auth.user = OWNER;
		vi.stubGlobal('fetch', routedFetch({ create: () => jsonResponse(400, false, {
			error: {code: 'validation_failed', message: 'Validation failed', details: { name: 'Choose a different name.' }}
		}) }));
		render(Page);
		await openCreate();
		await fireEvent.input(screen.getByLabelText('Name'), { target: { value: 'Existing key' } });
		await fireEvent.click(screen.getByRole('button', {name: 'Create key'}));
		expect(await screen.findByText('Choose a different name.')).toBeInTheDocument();
		expect(screen.getByLabelText('Name')).toHaveValue('Existing key');
		expect(screen.getByRole('button', { name: 'Create key' })).toBeEnabled();
	});

	it('loads existing keys', async () => {
		auth.user = OWNER;
		vi.stubGlobal('fetch', routedFetch({}));
		render(Page);
		await waitFor(() => {
			expect(screen.getByText('CI reader')).toBeInTheDocument();
			expect(screen.getByText(/ppkey_abc123/)).toBeInTheDocument();
		});
	});
});
