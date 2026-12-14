import { MAX_MARKDOWN_BYTES, markdownElement, markdownImportBlocks } from './markdown';
import { MarkdownNode } from './components/posts/lexical/markdown-node';
import { createEditor, $getRoot, $createParagraphNode, type LexicalEditor } from 'lexical';
import { $generateHtmlFromNodes, $generateNodesFromDOM } from '@lexical/html';
import { POST_NODES } from './components/posts/lexical/post-nodes';

export { MAX_MARKDOWN_BYTES, safeImportURL } from './markdown';

export async function readMarkdownFile(file: File): Promise<string> {
	if (!/\.(md|markdown)$/i.test(file.name)) throw new Error('Choose a .md or .markdown file.');
	if (file.size > MAX_MARKDOWN_BYTES) throw new Error('Markdown files must be at most 1 MiB.');
	const bytes = await file.arrayBuffer();
	try {
		const source = new TextDecoder('utf-8', { fatal: true }).decode(bytes);
		if (!source.includes('\0')) return source;
	} catch { /* Invalid UTF-8. */ }
	throw new Error('Markdown must be UTF-8 text without null bytes.');
}

/** Mirrors only the server's frontmatter delimiters. YAML is parsed and
 * validated by the server, never interpreted here. */
export function markdownBody(source: string): string {
	const normalized = source.replace(/^\uFEFF/, '').replace(/\r\n/g, '\n');
	const lines = normalized.split('\n');
	if (lines[0].trim() !== '---') return normalized;
	const end = lines.findIndex((line, index) => index > 0 && ['---', '...'].includes(line.trim()));
	if (end < 0) throw new Error('YAML frontmatter is missing its closing delimiter.');
	return lines.slice(end + 1).join('\n');
}

// Adapt the sanitized GFM markup to the DOM importers registered by POST_NODES.
function appendRichText(editor: LexicalEditor, section: HTMLElement) {
	for (const del of section.querySelectorAll('del')) {
		const strike = document.createElement('s');
		strike.append(...del.childNodes);
		del.replaceWith(strike);
	}
	for (const code of section.querySelectorAll('pre > code')) {
		// Lexical treats multiline <code> as another block inside <pre>.
		const pre = code.parentElement!;
		if (code.className) pre.dataset.language = code.className.slice('language-'.length);
		pre.textContent = (code.textContent ?? '').replace(/\n$/, '');
	}
	for (const p of section.querySelectorAll(':scope > p')) {
		if (p.childNodes.length === 1 && p.firstChild instanceof HTMLImageElement) p.replaceWith(p.firstChild);
	}
	const root = $getRoot();
	for (const node of $generateNodesFromDOM(editor, section)) {
		// Escaped block HTML may arrive as a top-level text node.
		root.append(node.isInline() ? $createParagraphNode().append(node) : node);
	}
}

/** Uses the same node classes as the writing editor, so saved imports can be
 * opened and edited normally. Raw HTML remains text; HTML exported here is
 * still sanitized server-side before preview or persistence. */
export function convertMarkdown(source: string): { content_json: string; content_html: string } {
	if (new TextEncoder().encode(source).byteLength > MAX_MARKDOWN_BYTES) {
		throw new Error('Markdown files must be at most 1 MiB.');
	}
	return convertBody(markdownBody(source));
}

function convertBody(body: string) {
	const editor = createEditor({
		namespace: 'pocketpress-markdown-import',
		nodes: POST_NODES,
		onError: (error) => { throw error; }
	});
	editor.update(() => {
		if (!body.trim()) throw new Error('The Markdown body is empty.');
		for (const block of markdownImportBlocks(body)) {
			if (typeof block === 'string') $getRoot().append(new MarkdownNode(block));
			else appendRichText(editor, block);
		}
		if ($getRoot().isEmpty()) throw new Error('The Markdown body is empty.');
	}, { discrete: true });
	const state = editor.getEditorState();
	const content_json = JSON.stringify(state.toJSON());
	const content_html = state.read(() => $generateHtmlFromNodes(editor, null));
	return { content_json, content_html };
}

// Compare visible content, links and image references before changing stored
// editor state. Lexical adds presentation markup and normalizes whitespace.
function signature(dom: ParentNode) {
	return JSON.stringify([
		dom.textContent?.replace(/\s+/g, ''),
		[...dom.querySelectorAll('a, img')].map(el => [
			el.getAttribute('href'), el.getAttribute('src'), el.getAttribute('alt') ?? ''
		])
	]);
}

type StoredBlock = { type: string; source?: string };

/** Convert just the source nodes, preserving sibling nodes and root metadata.
 * A stored block is already body text. Never parse its opening rule as YAML. */
export function expandMarkdownBlocks(json: string) {
	const doc = JSON.parse(json || '{}');
	const children: StoredBlock[] = doc?.root?.children;
	if (!Array.isArray(children)) return null;
	let changed = false;
	const next = children.flatMap(block => {
		if (block.type !== 'markdown' || !block.source?.trim()) return [block];
		const converted = convertBody(block.source);
		const nodes: StoredBlock[] = JSON.parse(converted.content_json).root.children;
		if (nodes.length === 1 && nodes[0].type === 'markdown') return [block];
		const template = document.createElement('template');
		template.innerHTML = converted.content_html;
		if (signature(markdownElement(block.source)) !== signature(template.content)) {
			throw new Error('Text or links differ. Review this entry manually.');
		}
		changed = true;
		return nodes;
	});
	if (!changed) return null;
	doc.root.children = next;
	return { json: JSON.stringify(doc), blocks: next.length, special: next.filter(n => n.type === 'markdown').length };
}
