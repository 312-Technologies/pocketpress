import { MAX_MARKDOWN_BYTES, needsMarkdownBlock, safeImportURL } from './markdown';
import { MarkdownNode } from './components/posts/lexical/markdown-node';
import { createEditor, $getRoot, $isElementNode, $createTextNode, type ElementNode } from 'lexical';
import { $isLinkNode } from '@lexical/link';
import { $generateHtmlFromNodes } from '@lexical/html';
import {
	$convertFromMarkdownString, HEADING, QUOTE, UNORDERED_LIST, ORDERED_LIST,
	CODE, LINK, TEXT_FORMAT_TRANSFORMERS, type ElementTransformer
} from '@lexical/markdown';
import { ImageNode, $createImageNode } from './components/posts/lexical/image-node';
import { HorizontalRuleNode, $createHorizontalRuleNode } from './components/posts/lexical/hr-node';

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

const IMAGE: ElementTransformer = {
	type: 'element', dependencies: [ImageNode],
	regExp: /^ {0,3}!\[([^\]]*)\]\((\S+?)(?:\s+"[^"]*")?\)\s*$/,
	export: () => null,
	replace: (parent, _children, match) => {
		if (safeImportURL(match[2]) && !match[2].toLowerCase().startsWith('mailto:')) {
			parent.replace($createImageNode({ src: match[2], alt: match[1] }));
		} else {
			parent.clear().append($createTextNode(match[1]));
		}
	}
};

const HR: ElementTransformer = {
	type: 'element', dependencies: [HorizontalRuleNode],
	regExp: /^ {0,3}(?:(?:\*\s*){3,}|(?:-\s*){3,}|(?:_\s*){3,})$/,
	export: () => null,
	replace: (parent) => { parent.replace($createHorizontalRuleNode()); }
};

function removeUnsafeLinks(parent: ElementNode) {
	for (const child of parent.getChildren()) {
		if ($isElementNode(child)) removeUnsafeLinks(child);
		if ($isLinkNode(child) && !safeImportURL(child.getURL())) {
			for (const text of child.getChildren()) child.insertBefore(text);
			child.remove();
		}
	}
}

/** Uses the same node classes as the writing editor, so saved imports can be
 * opened and edited normally. Raw HTML remains text; HTML exported here is
 * still sanitized server-side before preview or persistence. */
export function convertMarkdown(source: string): { content_json: string; content_html: string } {
	if (new TextEncoder().encode(source).byteLength > MAX_MARKDOWN_BYTES) {
		throw new Error('Markdown files must be at most 1 MiB.');
	}
	const editor = createEditor({
		namespace: 'pocketpress-markdown-import',
		nodes: POST_NODES,
		onError: (error) => { throw error; }
	});
	editor.update(() => {
		const body = markdownBody(source);
		if (!body.trim()) throw new Error('The Markdown body is empty.');
		if (needsMarkdownBlock(body)) {
			$getRoot().append(new MarkdownNode(body));
			return;
		}
		$convertFromMarkdownString(body, [
			IMAGE, HR, HEADING, QUOTE, UNORDERED_LIST, ORDERED_LIST, CODE, LINK, ...TEXT_FORMAT_TRANSFORMERS
		]);
		removeUnsafeLinks($getRoot());
	}, { discrete: true });
	const state = editor.getEditorState();
	const content_json = JSON.stringify(state.toJSON());
	const content_html = state.read(() => $generateHtmlFromNodes(editor, null));
	return { content_json, content_html };
}
