import DOMPurify from 'dompurify';
import { Marked, type Token } from 'marked';
import { mathExtensions } from './markdown-math';

export const MAX_MARKDOWN_BYTES = 1 << 20;
export const callouts = ['Note', 'Tip', 'Important', 'Warning', 'Caution'] as const;
export const snippets = {
	math: '$$\n\\frac{1}{n}\\sum_{i=1}^{n} x_i\n$$',
	mermaid: '```mermaid\nflowchart LR\n  A[Draft] --> B[Review] --> C[Publish]\n```',
	table: '| Item | Status |\n| --- | --- |\n| Draft | Ready |',
	tasks: '- [x] Write draft\n- [ ] Review'
};
export const calloutSnippet = (kind: typeof callouts[number]) => `> [!${kind.toUpperCase()}]\n> Your message here.`;

const marker = /^\[!(NOTE|TIP|IMPORTANT|WARNING|CAUTION)\][ \t]*(?:\r?\n|$)/i;
const gfm = new Marked({
	gfm: true,
	extensions: mathExtensions,
	renderer: {
		html({ text }) {
			return text.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;');
		},
		// Read-only tasks, including in feeds where form controls are stripped.
		checkbox({ checked }) { return checked ? '☑' : '☐'; }
	}
});

export function safeImportURL(value: string): boolean {
	if (!value.trim() || /[\u0000-\u0020\u007f]/.test(value)) return false;
	try {
		const url = new URL(value, 'https://pocketpress.invalid/');
		return ['http:', 'https:', 'mailto:'].includes(url.protocol) && !url.username && !url.password;
	} catch { return false; }
}

function requiresSource(token: Token) {
	return token.type === 'inlineMath' || token.type === 'displayMath' || token.type === 'table' ||
		(token.type === 'blockquote' && marker.test(token.text)) ||
		(token.type === 'code' && /^(mermaid|math|katex)(?:\s|$)/i.test(token.lang ?? ''));
}

// Plain-text paste still offers the original Markdown as a single source block.
export function needsMarkdownBlock(source: string) {
	let extended = false;
	gfm.walkTokens(gfm.lexer(source), (token) => {
		if (requiresSource(token) || token.type === 'del' || (token.type === 'list_item' && token.task) ||
			(token.type === 'link' && !token.raw.startsWith('['))) extended = true;
	});
	return extended;
}

// Lex once so that links can resolve definitions anywhere in the file.
// Only unsupported rich blocks need their own Markdown source.
export function* markdownImportBlocks(source: string) {
	let rich: Token[] = [];
	for (const block of gfm.lexer(source)) {
		if (block.type === 'space' || block.type === 'def') continue;
		let keepSource = false;
		gfm.walkTokens([block], token => {
			if (requiresSource(token)) keepSource = true;
		});
		if (keepSource) {
			if (rich.length) yield sanitizedMarkdown(gfm.parser(rich));
			rich = [];
			yield block.raw.trimEnd();
		} else {
			rich.push(block);
		}
	}
	if (rich.length) yield sanitizedMarkdown(gfm.parser(rich));
}

export function markdownElement(source: string): HTMLElement {
	return sanitizedMarkdown(gfm.parse(source, { async: false }));
}

function sanitizedMarkdown(html: string): HTMLElement {
	const section = document.createElement('section');
	section.className = 'pp-markdown';
	const fragment = DOMPurify.sanitize(html, {
		RETURN_DOM_FRAGMENT: true,
		ALLOWED_TAGS: ['p', 'br', 'hr', 'h1', 'h2', 'h3', 'h4', 'h5', 'h6', 'ul', 'ol', 'li',
			'blockquote', 'pre', 'code', 'strong', 'em', 'del', 'a', 'img', 'table', 'thead', 'tbody', 'tr', 'th', 'td'],
		ALLOWED_ATTR: ['href', 'src', 'alt', 'class', 'start', 'align'],
		ALLOW_DATA_ATTR: false, ALLOW_ARIA_ATTR: false
	});
	if (!fragment) throw new Error('Unable to sanitize Markdown.');
	for (const link of fragment.querySelectorAll('a')) {
		if (!safeImportURL(link.getAttribute('href') ?? '')) link.replaceWith(...link.childNodes);
	}
	for (const image of fragment.querySelectorAll('img')) {
		const src = image.getAttribute('src') ?? '';
		if (!safeImportURL(src) || /^mailto:/i.test(src)) image.replaceWith(image.alt);
	}
	for (const code of fragment.querySelectorAll('pre > code[class]')) {
		if (/^language-mermaid$/i.test(code.className)) code.className = 'language-mermaid';
		else if (/^language-(math|katex)$/i.test(code.className)) code.className = 'language-math';
		else if (!/^language-[\w.+#-]{1,48}$/.test(code.className)) code.removeAttribute('class');
	}
	for (const quote of fragment.querySelectorAll('blockquote')) {
		const first = quote.firstElementChild;
		const text = first?.firstChild;
		if (first?.tagName !== 'P' || text?.nodeType !== Node.TEXT_NODE) continue;
		const match = marker.exec(text.textContent ?? '');
		if (!match) continue;
		const kind = match[1].toLowerCase();
		quote.className = 'pp-callout-' + kind;
		const label = document.createElement('p');
		const strong = document.createElement('strong');
		strong.textContent = kind[0].toUpperCase() + kind.slice(1);
		label.append(strong);
		quote.prepend(label);
		text.textContent = text.textContent!.slice(match[0].length);
		if (first.childNodes.length === 1 && !text.textContent) first.remove();
	}
	section.append(fragment);
	return section;
}
