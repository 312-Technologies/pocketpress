import type { TokenizerAndRendererExtension } from 'marked';

function escapeTeX(text: string) {
	return text.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;');
}

// Recognize math before Markdown consumes TeX backslashes, underscores and
// asterisks. Code fences and inline code are tokenized atomically by Marked.
export const mathExtensions: TokenizerAndRendererExtension[] = [
	{
		name: 'displayMath',
		level: 'block',
		start: (src) => src.search(/^ {0,3}\$\$/m),
		tokenizer(src) {
			const match = /^ {0,3}\$\$([\s\S]*?)\$\$[ \t]*(?:\r?\n|$)/.exec(src);
			if (match && match[1].trim()) return { type: 'displayMath', raw: match[0], text: match[1].trim() };
		},
		renderer(token) {
			return '<pre><code class="language-math">' + escapeTeX(token.text) + '</code></pre>\n';
		}
	},
	{
		name: 'inlineMath',
		level: 'inline',
		start: (src) => src.indexOf('$'),
		tokenizer(src) {
			// No spaces just inside delimiters or digit after a closing dollar.
			// This leaves prices such as "$5 and $10" alone.
			const match = /^\$(?![\s$])((?:\\[^\n]|[^\\$\n\x60])+?)(?<!\s)\$(?![\d$])/.exec(src);
			if (match) return { type: 'inlineMath', raw: match[0], text: match[1] };
		},
		renderer(token) {
			return '<code class="language-math">' + escapeTeX(token.text) + '</code>';
		}
	}
];
