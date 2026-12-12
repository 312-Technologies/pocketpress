import { DecoratorNode, type DOMExportOutput, type NodeKey, type SerializedLexicalNode } from 'lexical';
import { markdownElement } from '../../../markdown';

type SerializedMarkdownNode = SerializedLexicalNode & { source: string };

// Store only Markdown. Neither cached HTML nor an SVG supplied by a client is
// used to reconstruct the editor preview.
export class MarkdownNode extends DecoratorNode<null> {
	__source: string;

	constructor(source: string, key?: NodeKey) {
		super(key);
		this.__source = source;
	}

	static getType() { return 'markdown'; }
	static clone(node: MarkdownNode) { return new MarkdownNode(node.__source, node.__key); }
	static importJSON(data: SerializedMarkdownNode) {
		return new MarkdownNode(typeof data.source === 'string' ? data.source : '');
	}
	exportJSON(): SerializedMarkdownNode {
		return { type: 'markdown', version: 1, source: this.__source };
	}
	getTextContent() { return this.__source; }
	createDOM() {
		const block = document.createElement('div');
		block.contentEditable = 'false';
		block.className = 'my-4 min-w-0 rounded-lg border border-border bg-card';
		const edit = document.createElement('button');
		edit.type = 'button';
		edit.className = 'block w-full border-b border-border bg-muted/40 px-4 py-2 text-start text-xs font-medium text-muted-foreground hover:text-foreground';
		edit.dataset.markdownKey = this.__key;
		edit.textContent = 'Edit Markdown';
		const preview = markdownElement(this.__source);
		preview.classList.add('p-4');
		for (const link of preview.querySelectorAll('a')) link.removeAttribute('href');
		block.append(edit, preview);
		queueMicrotask(() => { if (preview.isConnected) void window.PocketPressMarkdown?.render(preview); });
		return block;
	}
	updateDOM(previous: MarkdownNode) { return previous.__source !== this.__source; }
	exportDOM(): DOMExportOutput { return { element: markdownElement(this.__source) }; }
	decorate() { return null; }
	isInline() { return false; }
}
