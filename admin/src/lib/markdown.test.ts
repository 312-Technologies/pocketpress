import { describe, expect, it } from 'vitest';
import { markdownElement, callouts, calloutSnippet, snippets } from './markdown';
import { convertMarkdown } from './markdown-import';

describe('GitHub Flavored Markdown', () => {
	it('renders aligned tables, tasks, strike, links and language fences', () => {
		const el = markdownElement('| Name | Done |\n| :--- | ---: |\n| **A** | 2 |\n\n- [x] ship\n- [ ] ~~wait~~\n\nhttps://example.com\n\n```ts\nconst a = 1;\n```');
		expect(el.querySelector('td strong')).toHaveTextContent('A');
		expect(el.querySelector('td:last-child')).toHaveAttribute('align', 'right');
		expect(el.querySelector('del')).toHaveTextContent('wait');
		expect(el.textContent).toContain('☑ ship');
		expect(el.textContent).toContain('☐ wait');
		expect(el.querySelector('a')).toHaveAttribute('href', 'https://example.com');
		expect(el.querySelector('pre code.language-ts')).toHaveTextContent('const a');
	});
	it.each(callouts)('formats %s without losing nested Markdown', (kind) => {
		const el = markdownElement(calloutSnippet(kind) + '\n>\n> - **Next**\n\n> Normal quote');
		const alert = el.querySelector('.pp-callout-' + kind.toLowerCase());
		expect(alert?.querySelector('strong')).toHaveTextContent(kind);
		expect(alert?.querySelector('li strong')).toHaveTextContent('Next');
		expect(alert?.textContent).not.toContain('[!');
		expect(el.querySelector('blockquote:not([class])')).toHaveTextContent('Normal quote');
	});
	it('keeps fenced content literal, escapes raw tags and blocks unsafe URLs', () => {
		const el = markdownElement('```md\n> [!NOTE]\n> example\n```\n\n<script>alert(1)</script>\n\n[x](javascript:alert) ![a](data:image/png;base64,xxx) [x](https://a:b@example.com)');
		expect(el.querySelector('script, img, a, blockquote')).toBeNull();
		expect(el.querySelector('code')).toHaveTextContent('[!NOTE]');
		expect(el.textContent).toContain('<script>');
	});
	it('imports GFM source without frontmatter and exports inert Mermaid code', () => {
		const body = [snippets.mermaid, snippets.table, snippets.tasks, calloutSnippet('Tip')].join('\n\n');
		const result = convertMarkdown('---\ntitle: Hello\n---\n' + body);
		expect(JSON.parse(result.content_json).root.children).toMatchObject([
			{ type: 'markdown', source: snippets.mermaid },
			{ type: 'markdown', source: snippets.table },
			{ type: 'list' },
			{ type: 'markdown', source: calloutSnippet('Tip') }
		]);
		expect(result.content_html).toContain('class="language-mermaid"');
		expect(result.content_html).toContain('class="pp-callout-tip"');
		expect(result.content_html).toContain('<table>');
		expect(result.content_html).not.toContain('<svg');
	});
});

describe('KaTeX', () => {
	it('preserves TeX before processing Markdown and escapes HTML in formulas', () => {
		const inline = '\\frac{x_1 + x_2}{2} < y';
		const source = 'Mean $' + inline + '$.\n\n' + snippets.math;
		const el = markdownElement(source);
		expect(el.querySelector('p > code.language-math')?.textContent).toBe(inline);
		expect(el.querySelector('pre > code.language-math')?.textContent).toBe('\\frac{1}{n}\\sum_{i=1}^{n} x_i');
		expect(el.innerHTML).toContain('&lt; y');
		expect(JSON.parse(convertMarkdown(source).content_json).root.children).toMatchObject([
			{ source: 'Mean $' + inline + '$.' }, { source: snippets.math }
		]);
	});
	it('distinguishes prices, escaped delimiters and literal code from math', () => {
		const el = markdownElement('Costs $5 or $10. \\$literal\\$ and `$x$`.\n\n```js\nlet y = "$x$";\n```');
		expect(el.querySelector('.language-math')).toBeNull();
		expect(el.textContent).toContain('Costs $5 or $10');
		expect(el.textContent).toContain('$literal$');
	});
	it('handles fenced equations, single-line display and inline math together', () => {
		const el = markdownElement('```math\nx^2\n```\n\n$$y^2$$\n\n$z^2$');
		expect(el.querySelectorAll('pre > code.language-math')).toHaveLength(2);
		expect(el.querySelectorAll('p > code.language-math')).toHaveLength(1);
	});
});
