import { fireEvent, render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, expect, it, vi } from 'vitest';
import { auth } from '$lib/auth.svelte';
import Integrations from './+page.svelte';
import StockImages from '$lib/components/media/StockImages.svelte';

afterEach(() => {
	auth.user = null;
	vi.unstubAllGlobals();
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

it('manages both stock sources without loading form settings or the form list', async () => {
	auth.user = {
		id: '1', name: 'Owner', email: 'owner@example.org', role: 'owner',
		active: true, last_login_at: null, created_at: '2026-01-01T00:00:00Z'
	};
	const fetch = vi.fn(async (url: string, init: RequestInit) => {
		if (url === '/api/admin/v1/integrations') return Response.json({
			storage: { driver: 's3', available: true, max_upload_mb: 10 },
			settings: { pexels: false, unsplash: false }
		});
		if (url.endsWith('/unsplash') && init.method === 'PUT') return new Response(null, { status: 204 });
		throw new Error('Unexpected request');
	});
	vi.stubGlobal('fetch', fetch);
	render(Integrations);
	expect(await screen.findByText('S3-compatible storage')).toBeInTheDocument();
	expect(screen.queryByText('Form email')).not.toBeInTheDocument();
	expect(fetch).toHaveBeenCalledTimes(1);
	const input = screen.getByLabelText('Unsplash access key');
	await fireEvent.input(input, { target: { value: 'sample-key' } });
	await fireEvent.click(screen.getByRole('button', { name: 'Connect Unsplash' }));
	expect(await screen.findByRole('link', { name: 'Browse photos' })).toHaveAttribute('href', '/media?stock=unsplash');
	expect(input).toHaveValue('');
	expect(screen.getByRole('button', { name: 'Connect Pexels' })).toBeInTheDocument();
});

it('switches to Unsplash and links the selected photo by string ID with credit', async () => {
	const media = { id: 'media-id', url: 'https://images.unsplash.com/lake?ixid=test' };
	const onImport = vi.fn();
	const fetch = vi.fn(async (url: string) => {
		if (url.endsWith('/import')) return Response.json({ media });
		if (url.includes('/pexels/')) return Response.json({ photos: [], total_results: 0 });
		return Response.json({ photos: [{ id: 'aX-24', alt: 'Lake', photographer: 'Ada',
			url: 'https://unsplash.com/@ada?utm_source=pocketpress&utm_medium=referral', src: { medium: media.url } }], total_results: 1 });
	});
	vi.stubGlobal('fetch', fetch);
	render(StockImages, { folder: 'travel', onImport, onClose: vi.fn() });
	await screen.findByText('No photos found.');
	await fireEvent.click(screen.getByRole('button', { name: 'Unsplash' }));
	expect(await screen.findByRole('link', { name: 'Ada' })).toHaveAttribute('href', expect.stringContaining('unsplash.com/@ada'));
	await fireEvent.click(screen.getByRole('button', { name: 'Import photo by Ada' }));
	await waitFor(() => expect(onImport).toHaveBeenCalledWith(media));
	expect(fetch).toHaveBeenCalledWith('/api/admin/v1/integrations/unsplash/import', expect.objectContaining({
		method: 'POST', body: JSON.stringify({ id: 'aX-24', folder_id: 'travel' })
	}));
});
