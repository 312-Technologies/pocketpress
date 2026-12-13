import { DecoratorNode, type DOMConversionMap, type NodeKey, type SerializedLexicalNode } from 'lexical';

export type Bookmark = { title: string; url: string; label: string; description: string };
type SerializedBookmark = SerializedLexicalNode & Bookmark;

export function validBookmarkURL(value: string) {
	if (!value || /[\s\\\u0000-\u001f]/.test(value)) return false;
	if (value.startsWith('/')) return !value.startsWith('//');
	try {
		const url = new URL(value);
		return /^https?:\/\//i.test(value) && !url.username && !url.password;
	} catch { return false; }
}

function text(value: unknown) {
	return typeof value === 'string' ? value.trim() : '';
}

export class BookmarkNode extends DecoratorNode<null> {
	__card: Bookmark;

	constructor(card: Bookmark, key?: NodeKey) {
		super(key);
		const url = text(card.url);
		this.__card = {
			title: text(card.title), label: text(card.label), description: text(card.description),
			url: validBookmarkURL(url) ? url : ''
		};
	}

	static getType() { return 'bookmark'; }
	static clone(node: BookmarkNode) { return new BookmarkNode(node.__card, node.__key); }
	static importJSON(data: SerializedBookmark) { return new BookmarkNode(data); }
	exportJSON(): SerializedBookmark { return { type: 'bookmark', version: 1, ...this.__card }; }
	getTextContent() { return [this.__card.label, this.__card.title, this.__card.description].filter(Boolean).join('\n'); }
	static importDOM(): DOMConversionMap {
		return {
			aside: (el) => {
				if (!el.classList.contains('pp-bookmark')) return null;
				const url = el.querySelector('a')?.getAttribute('href') ?? '';
				const title = text(el.querySelector('strong')?.textContent);
				if (!validBookmarkURL(url) || !title) return null;
				const label = text(el.querySelector('em')?.textContent);
				const description = text(el.querySelector('p')?.textContent);
				return { conversion: () => ({ node: new BookmarkNode({ title, url, label, description }), after: () => [] }), priority: 3 };
			}
		};
	}

	createDOM() {
		const card = document.createElement('button');
		card.type = 'button';
		card.contentEditable = 'false';
		card.dataset.bookmarkKey = this.__key;
		card.className = 'my-4 grid w-full min-w-0 gap-1 rounded-lg border border-border bg-card px-4 py-3 text-start hover:bg-muted/50';
		card.setAttribute('aria-label', 'Edit bookmark: ' + this.__card.title);
		const line = (value: string, style: string) => {
			if (!value) return;
			const span = document.createElement('span');
			span.className = style;
			span.textContent = value;
			card.append(span);
		};
		line((this.__card.label || 'Bookmark') + '  ↗', 'truncate text-xs font-medium text-muted-foreground');
		line(this.__card.title, 'break-words text-base font-semibold leading-snug');
		line(this.__card.description, 'line-clamp-2 text-sm text-muted-foreground');
		line(this.__card.url, 'mt-1 truncate text-xs text-muted-foreground');
		return card;
	}

	exportDOM() {
		const element = document.createElement('aside');
		element.className = 'pp-bookmark';
		element.style.cssText = 'border: 1px solid currentColor; border-radius: 10px; padding: 16px; margin: 20px 0';
		const a = document.createElement('a');
		if (this.__card.url) a.setAttribute('href', this.__card.url);
		if (this.__card.label) {
			const label = document.createElement('em');
			label.textContent = this.__card.label;
			a.append(label, document.createElement('br'));
		}
		const title = document.createElement('strong');
		title.textContent = this.__card.title;
		a.append(title);
		if (this.__card.description) {
			const description = document.createElement('p');
			description.textContent = this.__card.description;
			a.append(description);
		}
		element.append(a);
		return { element };
	}
	updateDOM(previous: BookmarkNode) { return previous.__card !== this.__card; }
	decorate() { return null; }
	isInline() { return false; }
}
