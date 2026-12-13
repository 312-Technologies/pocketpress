import { fireEvent, render, screen, waitFor, within } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';

import defaultLogo from '$lib/assets/pocketpress-rounded.svg';
import { auth } from '$lib/auth.svelte';
import Page from './+page.svelte';
import LanguagePage from '../languages/[locale]/+page.svelte';
import ApiPage from '../api/+page.svelte';

const OWNER = {
	id: 'owner-1',
	name: 'Ada Lovelace',
	email: 'ada@example.com',
	role: 'owner' as const,
	active: true,
	last_login_at: null,
	created_at: '2024-01-01T00:00:00Z'
};

const EDITOR = {
	id: 'editor-1',
	name: 'Grace Hopper',
	email: 'grace@example.com',
	role: 'editor' as const,
	active: true,
	last_login_at: null,
	created_at: '2024-01-01T00:00:00Z'
};

const SETTINGS = {
	site_name: 'PocketPress Blog',
	site_url: 'https://example.com',
	admin_title: 'PocketPress Admin',
	locale: 'en',
	timezone: 'UTC',
	default_author: null,
	cors_origins: ['https://example.com', 'https://www.example.com'],
	public_api_enabled: true,
	preview_url_template: 'https://example.com/api/preview?token={token}&slug={slug}',
	post_url_template: null,
	webhook_user_agent: 'PocketPress/0.1.0'
};

function jsonResponse(status: number, ok: boolean, body: unknown) {
	return { ok, status, text: async () => JSON.stringify(body) };
}

function routedFetch(routes: Record<string, () => ReturnType<typeof jsonResponse>>) {
	return vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
		const url = typeof input === 'string' ? input : input.toString();
		const method = (init?.method ?? 'GET').toUpperCase();
		const key = `${method} ${url}`;
		const handler = routes[key];
		if (!handler) {
			throw new Error(`Unhandled request in test: ${key}`);
		}
		return handler();
	});
}

describe('General settings page', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
		auth.user = null;
		auth.branding = { title: '', logo: null };
	});

	it('changes and restores the admin logo through the media picker', async () => {
		auth.user = OWNER;
		const logo = { id: 'logo-1', url: '/api/files/logo-1/brand.png' };
		const fetchMock = routedFetch({
			'GET /api/admin/v1/settings': () => jsonResponse(200, true, { settings: SETTINGS }),
			'GET /api/admin/v1/media-folders': () => jsonResponse(200, true, { folders: [] }),
			'GET /api/admin/v1/media?page=1&per_page=40&folder_id=': () => jsonResponse(200, true, {
				media: [{ ...logo, filename: 'brand.png', alt: '', mime: 'image/png', width: 100, height: 30, size: 1000 }],
				meta: { page: 1, per_page: 40, total_items: 1, total_pages: 1 }
			}),
			'PUT /api/admin/v1/settings/branding': vi.fn()
				.mockReturnValueOnce(jsonResponse(200, true, { branding: { title: SETTINGS.admin_title, logo } }))
				.mockReturnValueOnce(jsonResponse(200, true, { branding: { title: SETTINGS.admin_title, logo: null } }))
		});
		vi.stubGlobal('fetch', fetchMock);
		render(Page);

		await fireEvent.click(await screen.findByRole('button', { name: 'Choose logo' }));
		await fireEvent.click(await screen.findByText('brand.png'));
		expect(await screen.findByText('Admin logo updated.')).toBeInTheDocument();
		expect(auth.branding.logo).toEqual(logo);
		await fireEvent.click(screen.getByRole('button', { name: 'Restore default logo' }));
		expect(await screen.findByText('Default logo restored.')).toBeInTheDocument();
		expect(auth.branding.logo).toBeNull();
		expect(screen.getByAltText('')).toHaveAttribute('src', defaultLogo);
		const writes = fetchMock.mock.calls.filter(([, init]) => init?.method === 'PUT');
		expect(writes.map(([, init]) => JSON.parse(String(init?.body)))).toEqual([
			{ logo_id: logo.id },
			{ logo_id: null }
		]);
	});

	it('loads and renders settings for an owner', async () => {
		auth.user = OWNER;
		vi.stubGlobal(
			'fetch',
			routedFetch({
				'GET /api/admin/v1/settings': () => jsonResponse(200, true, { settings: SETTINGS })
			})
		);

		render(Page);

		await waitFor(() => {
			expect((screen.getByLabelText('Site name') as HTMLInputElement).value).toBe(
				'PocketPress Blog'
			);
		});
		expect((screen.getByLabelText('Site URL') as HTMLInputElement).value).toBe(
			'https://example.com'
		);
		expect(screen.getByRole('combobox', { name: 'Default language' })).toHaveDisplayValue('English');
		expect(screen.getByRole('option', { name: 'Türkçe' })).toHaveValue('tr');
		expect(screen.getByRole('button', { name: 'Timezone' })).toHaveTextContent('UTC');
		expect(screen.queryByRole('checkbox', { name: 'Public API enabled' })).not.toBeInTheDocument();
	});

	it('keeps translation settings hidden until the owner opts in', async () => {
		auth.user = OWNER;
		const fetchMock = routedFetch({
			'GET /api/admin/v1/settings': () => jsonResponse(200, true, { settings: SETTINGS }),
			'PATCH /api/admin/v1/settings': () => jsonResponse(200, true, {
				settings: { ...SETTINGS, multilingual_enabled: true, available_locales: ['en', 'tr'] }
			})
		});
		vi.stubGlobal('fetch', fetchMock);
		render(Page);
		const toggle = await screen.findByRole('checkbox', { name: 'Multilingual publishing' });
		expect(toggle).not.toBeChecked();
		expect(screen.queryByLabelText('Available languages')).not.toBeInTheDocument();
		await fireEvent.click(toggle);
		await fireEvent.click(screen.getByLabelText('Available languages'));
		await fireEvent.input(screen.getByRole('textbox', { name: 'Search languages' }), { target: { value: 'Turkish' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Türkçe' }));
		expect(screen.queryByLabelText('Localized site title')).not.toBeInTheDocument();
		expect(screen.queryByRole('button', { name: 'Remove English' })).not.toBeInTheDocument();
		const defaultLanguage = screen.getByRole('combobox', {name:'Default language'});
		await fireEvent.change(defaultLanguage, {target:{value:'tr'}});
		expect(defaultLanguage).toHaveValue('tr');
		await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
		await waitFor(() => {
			const call = fetchMock.mock.calls.find(([, init]) => init?.method === 'PATCH');
			expect(JSON.parse(String(call?.[1]?.body))).toEqual({
				locale: 'tr', multilingual_enabled: true, available_locales: ['tr', 'en']
			});
		});
	});

	it('opens a saved language on its own page and preserves the other profiles', async () => {
		auth.user = OWNER;
		const settings = { ...SETTINGS, multilingual_enabled: true, available_locales: ['en', 'tr'],
			locale_profiles: { en: { site_title: 'English blog' }, tr: { label: 'Türkçe' } } };
		const fetchMock = routedFetch({
			'GET /api/admin/v1/settings': () => jsonResponse(200, true, { settings }),
			'PATCH /api/admin/v1/settings': () => jsonResponse(200, true, { settings })
		});
		vi.stubGlobal('fetch', fetchMock);
		const general = render(Page);
		expect(await screen.findByRole('link', { name: 'Settings for Türkçe' })).toHaveAttribute('href', '/settings/languages/tr');
		general.unmount();
		render(LanguagePage, { data: { locale: 'tr' } });
		const title = await screen.findByRole('textbox', { name: 'Localized site title' });
		expect(title).toHaveAttribute('placeholder', 'English blog');
		await fireEvent.input(title, { target: { value: 'Günlük' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
		expect(await screen.findByText('Saved')).toBeInTheDocument();
		const write = fetchMock.mock.calls.find(([, init]) => init?.method === 'PATCH');
		expect(JSON.parse(String(write?.[1]?.body))).toEqual({ locale_profiles: {
			en: { site_title: 'English blog' }, tr: { label: 'Türkçe', site_title: 'Günlük' }
		} });
	});

	it('shows the public content endpoints and preview template in API settings', async () => {
		auth.user = OWNER;
		vi.stubGlobal('fetch', routedFetch({
			'GET /api/admin/v1/settings': () => jsonResponse(200, true, { settings: SETTINGS })
		}));
		render(ApiPage);

		expect(await screen.findByRole('checkbox', { name: 'Public API enabled' })).toBeChecked();
		expect(screen.getByRole('link', { name: 'Posts JSON' })).toHaveAttribute('href', '/api/v1/posts');
		expect(screen.getByRole('link', { name: 'Pages JSON' })).toHaveAttribute('href', '/api/v1/pages');
		expect(screen.getByLabelText('CORS origins')).toHaveValue('https://example.com\nhttps://www.example.com');
		expect(screen.getByText('https://example.com/api/preview?token={token}&slug={slug}')).toBeInTheDocument();
		expect(screen.queryByLabelText('Site name')).not.toBeInTheDocument();
	});

	it('blocks editors with a friendly no-access state and never calls the settings API', async () => {
		auth.user = EDITOR;
		const fetchMock = routedFetch({
			'GET /api/admin/v1/settings': () => jsonResponse(200, true, { settings: SETTINGS })
		});
		vi.stubGlobal('fetch', fetchMock);

		render(Page);

		expect(
			screen.getByText("You don't have access to this page. Ask an owner for access.")
		).toBeInTheDocument();
		expect(fetchMock).not.toHaveBeenCalled();
	});

	it('PATCHes only the fields that changed, leaving the rest untouched', async () => {
		auth.user = OWNER;
		const fetchMock = routedFetch({
			'GET /api/admin/v1/settings': () => jsonResponse(200, true, { settings: SETTINGS }),
			'PATCH /api/admin/v1/settings': () =>
				jsonResponse(200, true, { settings: { ...SETTINGS, site_name: 'New Name', admin_title: 'New Admin Title' } })
		});
		vi.stubGlobal('fetch', fetchMock);

		render(Page);

		await waitFor(() => {
			expect((screen.getByLabelText('Site name') as HTMLInputElement).value).toBe(
				'PocketPress Blog'
			);
		});

		const branding = within(screen.getByRole('region', { name: 'Admin branding' }));
		const title = branding.getByRole<HTMLInputElement>('textbox', { name: 'Admin title' });
		const siteName = screen.getByRole<HTMLInputElement>('textbox', { name: 'Site name' });
		expect(title).toHaveValue(SETTINGS.admin_title);
		expect(title.form).toBe(siteName.form);
		await fireEvent.input(title, { target: { value: 'New Admin Title' } });
		await fireEvent.input(siteName, { target: { value: 'New Name' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Save' }));

		await waitFor(() => {
			expect(screen.getByText(/^Saved \d{2}:\d{2}$/)).toBeInTheDocument();
		});

		const patchCall = fetchMock.mock.calls.find(
			([, init]) => (init as RequestInit | undefined)?.method === 'PATCH'
		);
		expect(patchCall).toBeDefined();
		const body = JSON.parse(String((patchCall?.[1] as RequestInit).body));
		expect(body).toEqual({ site_name: 'New Name', admin_title: 'New Admin Title' });
		expect(auth.adminTitle).toBe('New Admin Title');
	});

	it('explains each API setting without changing the form or saving it', async () => {
		auth.user = OWNER;
		const fetchMock = routedFetch({
			'GET /api/admin/v1/settings': () => jsonResponse(200, true, {
				settings: { ...SETTINGS, post_url_template: 'https://example.com/blog/{slug}' }
			})
		});
		vi.stubGlobal('fetch', fetchMock);
		render(ApiPage);
		const toggle = await screen.findByRole('checkbox', { name: 'Public API enabled' });
		const controls = [
			['Public API enabled', 'content:read'], ['CORS origins', 'http://localhost:3000'],
			['Content endpoints', 'per_page=10'], ['Preview URL template', '{collection}'],
			['Post URL template', '/blog/first-post'], ['Page URL template', '/about'],
			['Discovery links', 'feed reader']
		];
		for (const [label, text] of controls) {
			await fireEvent.click(screen.getByRole('button', { name: 'About ' + label }));
			const help = await screen.findByRole('dialog', { name: label + ' help' });
			expect(help).toHaveTextContent(text);
			await fireEvent.click(within(help).getByRole('button', { name: 'Close help' }));
			await waitFor(() => expect(help).not.toBeInTheDocument());
		}
		expect(toggle).toBeChecked();
		expect(fetchMock).toHaveBeenCalledTimes(1);
	});

	it('sends cors_origins as a diffed array, one origin per textarea line', async () => {
		auth.user = OWNER;
		const fetchMock = routedFetch({
			'GET /api/admin/v1/settings': () => jsonResponse(200, true, { settings: SETTINGS }),
			'PATCH /api/admin/v1/settings': () =>
				jsonResponse(200, true, {
					settings: { ...SETTINGS, cors_origins: ['https://example.com'] }
				})
		});
		vi.stubGlobal('fetch', fetchMock);

		render(ApiPage);

		await waitFor(() => {
			expect((screen.getByLabelText(/CORS origins/) as HTMLTextAreaElement).value).toContain(
				'https://www.example.com'
			);
		});

		await fireEvent.input(screen.getByLabelText(/CORS origins/), {
			target: { value: 'https://example.com' }
		});
		await fireEvent.click(screen.getByRole('button', { name: 'Save' }));

		await waitFor(() => {
			expect(screen.getByText(/^Saved \d{2}:\d{2}$/)).toBeInTheDocument();
		});

		const patchCall = fetchMock.mock.calls.find(
			([, init]) => (init as RequestInit | undefined)?.method === 'PATCH'
		);
		const body = JSON.parse(String((patchCall?.[1] as RequestInit).body));
		expect(body).toEqual({ cors_origins: ['https://example.com'] });
	});

	it('saves a post URL template and reveals feed and sitemap links', async () => {
		auth.user = OWNER;
		const template = 'https://example.com/articles/{slug}';
		const fetchMock = routedFetch({
			'GET /api/admin/v1/settings': () => jsonResponse(200, true, { settings: SETTINGS }),
			'PATCH /api/admin/v1/settings': () => jsonResponse(200, true, {
				settings: { ...SETTINGS, post_url_template: template }
			})
		});
		vi.stubGlobal('fetch', fetchMock);
		render(ApiPage);
		await waitFor(() => expect(screen.getByLabelText('Post URL template')).toBeInTheDocument());
		expect(screen.queryByRole('link', { name: 'RSS feed' })).not.toBeInTheDocument();
		await fireEvent.input(screen.getByLabelText('Post URL template'), { target: { value: template } });
		await fireEvent.click(screen.getByRole('button', { name: 'Save' }));
		await waitFor(() => expect(screen.getByRole('link', { name: 'RSS feed' })).toHaveAttribute('href', '/api/v1/feed.xml'));
		expect(screen.getByRole('link', { name: 'Atom feed' })).toHaveAttribute('href', '/api/v1/atom.xml');
		expect(screen.getByRole('link', { name: 'Sitemap' })).toHaveAttribute('href', '/api/v1/sitemap.xml');
		const patchCall = fetchMock.mock.calls.find(([, init]) => (init as RequestInit | undefined)?.method === 'PATCH');
		expect(JSON.parse(String((patchCall?.[1] as RequestInit).body))).toEqual({ post_url_template: template });
	});

	it('renders per-field validation_failed errors from the server', async () => {
		auth.user = OWNER;
		vi.stubGlobal(
			'fetch',
			routedFetch({
				'GET /api/admin/v1/settings': () => jsonResponse(200, true, { settings: SETTINGS }),
				'PATCH /api/admin/v1/settings': () =>
					jsonResponse(400, false, {
						error: {
							code: 'validation_failed',
							message: 'Validation failed',
							details: { site_url: 'Site URL must be a valid URL.' }
						}
					})
			})
		);

		render(Page);

		await waitFor(() => {
			expect((screen.getByLabelText('Site URL') as HTMLInputElement).value).toBe(
				'https://example.com'
			);
		});

		await fireEvent.input(screen.getByLabelText('Site URL'), { target: { value: 'not-a-url' } });
		await fireEvent.click(screen.getByRole('button', { name: 'Save' }));

		await waitFor(() => {
			expect(screen.getByText('Site URL must be a valid URL.')).toBeInTheDocument();
		});
	});

	it('does not call PATCH when nothing changed', async () => {
		auth.user = OWNER;
		const fetchMock = routedFetch({
			'GET /api/admin/v1/settings': () => jsonResponse(200, true, { settings: SETTINGS })
		});
		vi.stubGlobal('fetch', fetchMock);

		render(Page);

		await waitFor(() => {
			expect((screen.getByLabelText('Site name') as HTMLInputElement).value).toBe(
				'PocketPress Blog'
			);
		});

		await fireEvent.click(screen.getByRole('button', { name: 'Save' }));

		await waitFor(() => {
			expect(screen.getByText(/^Saved \d{2}:\d{2}$/)).toBeInTheDocument();
		});
		expect(
			fetchMock.mock.calls.some(([, init]) => (init as RequestInit | undefined)?.method === 'PATCH')
		).toBe(false);
	});
});
