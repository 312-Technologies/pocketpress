import { describe, expect, it } from 'vitest';
import { createEditor } from 'lexical';
import { HeadingNode, QuoteNode } from '@lexical/rich-text';
import { ListNode, ListItemNode } from '@lexical/list';
import { LinkNode } from '@lexical/link';
import { CodeNode, CodeHighlightNode } from '@lexical/code';
import { ImageNode } from './components/posts/lexical/image-node';
import { HorizontalRuleNode } from './components/posts/lexical/hr-node';
import { convertMarkdown, markdownBody, readMarkdownFile, safeImportURL } from './markdown-import';

describe('Markdown import conversion', () => {
	it('removes only initial frontmatter, preserving body rules and fenced text', () => {
		expect(markdownBody('\uFEFF---\r\ntitle: Hi\r\n---\r\n# Hello\r\n\r\n---')).toBe('# Hello\n\n---');
		expect(markdownBody('# Hello\n\n---')).toBe('# Hello\n\n---');
		expect(() => markdownBody('---\ntitle: Hi')).toThrow(/closing delimiter/);
	});

	it('converts formatting to JSON that the normal writing editor can reopen', () => {
		const result = convertMarkdown('# Heading\n\nA **bold** paragraph with [a link](https://example.com).\n\n- First\n- Second\n\n> A quote\n\n```go\nfmt.Println("hello")\n```');
		expect(result.content_html).toContain('<h1');
		expect(result.content_html).toMatch(/<(b|strong)[ >]/);
		expect(result.content_html).toContain('<ul');
		expect(result.content_html).toContain('<blockquote');
		expect(result.content_html).toContain('https://example.com');
		expect(result.content_html).toContain('fmt.Println');
		const editor = createEditor({
			nodes: [HeadingNode, QuoteNode, ListNode, ListItemNode, LinkNode, CodeNode, CodeHighlightNode, ImageNode, HorizontalRuleNode],
			onError: (error) => { throw error; }
		});
		const restored = editor.parseEditorState(result.content_json);
		expect(restored.toJSON()).toEqual(JSON.parse(result.content_json));
	});

	it('imports GFM as editable blocks with resolved links and isolated special blocks', () => {
		const result = convertMarkdown([
			'## Özellikler', '~~Before~~ **After** https://example.org', '- [x] **Ship**\n- [ ] Wait',
			'| Key |\n| --- |\n| X |', 'See [details][guide].', '~~~ts\nconst x = 1;\n~~~',
			'> A quote', '[guide]: https://example.com/guide'
		].join('\n\n'));
		const nodes = JSON.parse(result.content_json).root.children;
		expect(nodes.map((n: { type: string }) => n.type)).toEqual([
			'heading', 'paragraph', 'list', 'markdown', 'paragraph', 'code', 'quote'
		]);
		expect(nodes[1].children[0].format & 4).toBe(4);
		expect(nodes[2].children).toHaveLength(2);
		expect(nodes[3].source).toBe('| Key |\n| --- |\n| X |');
		expect(nodes[5].language).toBe('ts');
		expect(result.content_html).toContain('href="https://example.org"');
		expect(result.content_html).toContain('href="https://example.com/guide"');
		expect(result.content_html).toContain('☑');
		expect(result.content_html).toContain('☐');
	});

	it('preserves standalone image and rule nodes and treats HTML as text', () => {
		const result = convertMarkdown('![A cat](https://example.com/cat.png)\n\n---\n\n<script>alert(1)</script>');
		expect(result.content_html).toContain('<img');
		expect(result.content_html).toContain('https://example.com/cat.png');
		expect(result.content_json).toContain('"type":"image"');
		expect(result.content_json).toContain('"type":"horizontalrule"');
		expect(result.content_html).not.toContain('<script>');
		expect(result.content_html).toContain('&lt;script&gt;');
	});

	it('does not turn fenced code into images, headings or horizontal rules', () => {
		const result = convertMarkdown('```md\n# Literal\n![Alt](https://example.com/cat.png)\n---\n```');
		expect(result.content_json).not.toContain('"type":"image"');
		expect(result.content_json).not.toContain('"type":"heading"');
		expect(result.content_json).not.toContain('"type":"horizontalrule"');
	});

	it('removes unsafe link and image URLs from both HTML and editor state', () => {
		const result = convertMarkdown('[Bad](javascript:alert)\n\n![Alt](data:text/html,bad)');
		expect(result.content_json).not.toContain('javascript:');
		expect(result.content_json).not.toContain('data:text');
		expect(result.content_html).not.toContain('href="javascript');
		expect(result.content_html).not.toContain('src="data:');
		expect(result.content_html).toContain('Bad');
		expect(result.content_html).toContain('Alt');
	});
});

describe('import URL policy', () => {
	it('accepts ordinary links and relative references, rejecting executable URLs and credentials', () => {
		for (const value of ['https://example.com/a', '/api/files/image/photo.png', './image.png', 'mailto:hello@example.com']) expect(safeImportURL(value)).toBe(true);
		for (const value of ['', 'javascript:alert(1)', 'data:text/html,bad', 'https://user:pass@example.com', 'java\nscript:alert(1)']) expect(safeImportURL(value)).toBe(false);
	});
});

describe('Markdown file validation', () => {
	it('accepts UTF-8 files with either extension and a BOM', async () => {
		for (const name of ['article.MD', 'article.markdown']) {
			expect(await readMarkdownFile(new File(['\uFEFF# İstanbul'], name))).toBe('# İstanbul');
		}
	});

	it('rejects invalid files and documents without a body', async () => {
		await expect(readMarkdownFile(new File(['text'], 'image.png'))).rejects.toThrow(/\.md/);
		await expect(readMarkdownFile(new File([new Uint8Array(1048577)], 'large.md'))).rejects.toThrow(/1 MiB/);
		for (const bytes of [[0xff], [0]]) {
			await expect(readMarkdownFile(new File([new Uint8Array(bytes)], 'bad.md'))).rejects.toThrow(/UTF-8/);
		}
		expect(() => convertMarkdown('---\ntitle: Empty\n---\n  ')).toThrow(/empty/);
	});
});
