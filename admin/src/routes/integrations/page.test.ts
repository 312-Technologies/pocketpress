import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, expect, it, vi } from 'vitest';
import { auth } from '$lib/auth.svelte';
import Integrations from './+page.svelte';
import StockImages from '$lib/components/media/StockImages.svelte';

afterEach(() => {
	auth.user = null;
	vi.unstubAllGlobals();
});

it('shows active storage and saves both notification choices independently', async () => {
	auth.user = {
		id: '1', name: 'Owner', email: 'owner@example.org', role: 'owner',
		active: true, last_login_at: null, created_at: '2026-01-01T00:00:00Z'
	};
	const requests: unknown[] = [];
	vi.stubGlobal('fetch', async (url: string, init: RequestInit) => {
		if (url === '/api/admin/v1/integrations') return Response.json({
			storage: { driver: 's3', available: true, max_upload_mb: 10 },
			settings: { smtp: { provider: 'resend', from: 'hello@example.org' }, pexels: false, rules: {} }
		});
		if (url === '/api/admin/v1/forms') return Response.json({ forms: [{
			id: 'contact', draft: { name: 'Contact', fields: [{ type: 'email', key: 'address', label: 'Your email' }] }
		}] });
		if (url === '/api/admin/v1/integrations/forms/contact' && init.method === 'PUT') {
			requests.push(JSON.parse(String(init.body)));
			return new Response(null, { status: 204 });
		}
		throw new Error('Unexpected request');
	});
	render(Integrations);
	expect(await screen.findByText('S3-compatible storage')).toBeInTheDocument();
	const team = screen.getByRole('checkbox', { name: /to the team/ });
	const confirm = screen.getByRole('checkbox', { name: /visitor a confirmation/ });
	const save = screen.getByRole('button', { name: 'Save notifications' });
	expect(team).not.toBeChecked();
	expect(confirm).not.toBeChecked();
	await fireEvent.click(team);
	await fireEvent.input(screen.getByLabelText('Notification address'), { target: { value: 'team@example.org' } });
	await fireEvent.click(confirm);
	await fireEvent.click(save);
	await waitFor(() => expect(requests[0]).toEqual({ recipient: 'team@example.org', email_field: 'address' }));
	await fireEvent.click(team);
	await fireEvent.click(save);
	await waitFor(() => expect(requests[1]).toEqual({ recipient: '', email_field: 'address' }));
	await fireEvent.click(confirm);
	await fireEvent.click(save);
	await waitFor(() => expect(requests[2]).toEqual({ recipient: '', email_field: '' }));
});

it('imports a photo into the current media folder by ID', async () => {
	const media = { id: 'media-id', alt: 'Lake' };
	const onImport = vi.fn();
	const fetch = vi.fn(async (url: string) => {
		if (url.endsWith('/import')) return Response.json({ media });
		return Response.json({ photos: [{ id: 45, alt: 'Lake', photographer: 'Ada', src: { medium: 'https://images.pexels.com/lake.jpeg' } }], total_results: 1 });
	});
	vi.stubGlobal('fetch', fetch);
	render(StockImages, { folder: 'travel', onImport, onClose: vi.fn() });
	await fireEvent.click(await screen.findByRole('button', { name: 'Import photo by Ada' }));
	await waitFor(() => expect(onImport).toHaveBeenCalledWith(media));
	expect(fetch).toHaveBeenCalledWith('/api/admin/v1/integrations/pexels/import', expect.objectContaining({
		method: 'POST', body: JSON.stringify({ id: 45, folder_id: 'travel' })
	}));
});

function renderPlunk(pin = '') {
	auth.user = {
		id: '1', name: 'Owner', email: 'owner@example.org', role: 'owner',
		active: true, last_login_at: null, created_at: '2026-01-01T00:00:00Z'
	};
	const requests: unknown[] = [];
	vi.stubGlobal('fetch', async (url: string, init: RequestInit) => {
		if (url === '/api/admin/v1/integrations') return Response.json({
			storage: { driver: 'local', available: true, max_upload_mb: 10 },
			settings: {
				smtp: { provider: 'plunk', from: 'forms@example.org', base_url: pin || 'https://api.example.org' },
				plunk_base_url: pin, pexels: false, rules: {}
			}
		});
		if (url === '/api/admin/v1/forms') return Response.json({ forms: [] });
		if (url === '/api/admin/v1/integrations/smtp' && init.method === 'PUT') {
			requests.push(JSON.parse(String(init.body)));
			return new Response(null, { status: 204 });
		}
		throw new Error('Unexpected request');
	});
	render(Integrations);
	return requests;
}

it('requires a new secret when switching self-hosted Plunk servers', async () => {
	const requests = renderPlunk();
	const url = await screen.findByLabelText('Plunk API base URL');
	const key = screen.getByLabelText('Secret API key');
	expect(key).not.toBeRequired();
	await fireEvent.input(url, { target: { value: 'https://second.example.org' } });
	expect(key).toBeRequired();
	expect(screen.getByRole('button', { name: 'Send test to me' })).toBeDisabled();
	await fireEvent.input(key, { target: { value: 'sk_new' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Save provider' }));
	await waitFor(() => expect(requests[0]).toEqual({
		provider: 'plunk', from: 'forms@example.org', base_url: 'https://second.example.org', token: 'sk_new'
	}));
	await waitFor(() => expect(key).toHaveValue(''));
});

it('locks a server-configured Plunk URL and clears the key before switching to SES', async () => {
	const requests = renderPlunk('http://plunk:8080');
	const url = await screen.findByLabelText('Plunk API base URL');
	expect(url).toHaveValue('http://plunk:8080');
	expect(url).toHaveAttribute('readonly');
	await fireEvent.input(screen.getByLabelText('Secret API key'), { target: { value: 'sk_plunk' } });
	await fireEvent.keyDown(screen.getByRole('button', { name: 'Email provider' }), { key: 'ArrowDown' });
	await fireEvent.pointerUp(await screen.findByRole('option', { name: 'Amazon SES' }), { pointerType: 'mouse' });
	const secret = await screen.findByLabelText('Secret access key');
	expect(secret).toHaveValue('');
	await fireEvent.input(screen.getByLabelText('AWS region'), { target: { value: 'eu-central-1' } });
	await fireEvent.input(screen.getByLabelText('Access key ID'), { target: { value: 'AKIAEXAMPLE123456789' } });
	await fireEvent.input(secret, { target: { value: 'secret' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Save provider' }));
	await waitFor(() => expect(requests[0]).toEqual({
		provider: 'ses', from: 'forms@example.org', region: 'eu-central-1',
		access_key_id: 'AKIAEXAMPLE123456789', token: 'secret'
	}));
});
