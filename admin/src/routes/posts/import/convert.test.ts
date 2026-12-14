import { fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, expect, it, vi } from 'vitest';
import { expandMarkdownBlocks } from '$lib/markdown-import';
import ConvertMarkdown from './ConvertMarkdown.svelte';

const stored = (source: string) => JSON.stringify({
	root: { type: 'root', version: 1, children: [
		{ type: 'bookmark', url: '/before', title: 'Before' },
		{ type: 'markdown', version: 1, source },
		{ type: 'image', src: '/after.jpg', altText: 'After' }
	] }
});

afterEach(() => { vi.unstubAllGlobals(); });

it('converts only rich sections, preserves other blocks and is idempotent', () => {
	const json = stored('---\n\n# Først\n\n[Details](/guide) and **bold**\n\n| A |\n| - |\n| B |\n\nLast paragraph\n\n~~~mermaid\nA-->B\n~~~');
	const result = expandMarkdownBlocks(json)!;
	expect(result.special).toBe(2);
	const nodes = JSON.parse(result.json).root.children;
	expect(nodes.map((n: { type: string }) => n.type)).toEqual([
		'bookmark', 'horizontalrule', 'heading', 'paragraph', 'markdown', 'paragraph', 'markdown', 'image'
	]);
	expect(nodes[0]).toEqual(JSON.parse(json).root.children[0]);
	expect(nodes.at(-1)).toEqual(JSON.parse(json).root.children[2]);
	expect(expandMarkdownBlocks(result.json)).toBeNull();
	expect(expandMarkdownBlocks('{}')).toBeNull();
});

it('scans all languages and kinds without writing, skips working drafts and guards scheduled edits', async () => {
	const scheduled = {
		id: 'one', slug: 'article', title: 'Article', status: 'scheduled', locale: 'tr',
		updated_at: '2026-12-14T01:00:00Z', scheduled_for: '2027-01-02T00:00:00Z',
		content_json: stored('## Title\n\n- [x] Done'), content_html: '<h2>Title</h2><ul><li>☑ Done</li></ul>'
	};
	const live = { ...scheduled, id: 'two', locale: 'en', slug: 'live', status: 'published' };
	const writes: Record<string, string>[] = [];
	const api = vi.fn(async (url: string, init?: RequestInit) => {
		const path = new URL(url, 'http://localhost');
		if (init?.method === 'PATCH') {
			const patch = JSON.parse(String(init.body));
			writes.push(patch);
			return Response.json({ post: { ...scheduled, ...patch } });
		}
		if (path.pathname.endsWith('/working-draft')) return Response.json({ post: live, working_draft: { id: 'abc' } });
		if (path.pathname.endsWith('/posts')) {
			expect(path.searchParams.has('locale')).toBe(false);
			const post = path.searchParams.get('kind') === 'page' ? live : scheduled;
			return Response.json({ posts: [post], meta: { total_pages: 1 } });
		}
		return Response.json({ post: path.pathname.endsWith('/one') ? scheduled : live });
	});
	vi.stubGlobal('fetch', api);
	render(ConvertMarkdown);
	await fireEvent.click(screen.getByText('Convert existing Markdown to editor blocks'));
	await fireEvent.click(screen.getByRole('button', { name: 'Scan entries' }));
	const submit = await screen.findByRole('button', { name: 'Convert 2 entries' });
	expect(writes).toHaveLength(0);
	await fireEvent.click(submit);
	expect(await screen.findByRole('alert')).toHaveTextContent('working draft');
	expect(writes).toEqual([{ expected_status: 'scheduled', expected_updated_at: scheduled.updated_at,
		expected_content_json: scheduled.content_json, content_json: expandMarkdownBlocks(scheduled.content_json)?.json }]);
	expect(screen.getByRole('status')).toHaveTextContent('2 scanned · 1 converted · 1 issue');
});
