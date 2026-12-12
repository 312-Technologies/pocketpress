// Use alongside pocketpress-markdown.css on sites consuming content_html.
(() => {
	const script = document.currentScript;
	const base = new URL('pp-render/', script.src);
	const loading = new Map();
	let sequence = 0;

	function load(name) {
		if (!loading.has(name)) {
			const ready = new Promise((resolve, reject) => {
				if (name === 'katex') {
					const css = document.createElement('link');
					css.rel = 'stylesheet';
					css.href = new URL('katex.min.css', base);
					document.head.append(css);
				}
				const bundle = document.createElement('script');
				bundle.onload = () => {
					try {
						const engine = window[name];
						if (!engine) throw new Error('Missing ' + name);
						if (name === 'mermaid') engine.initialize({
							startOnLoad: false, securityLevel: 'strict', suppressErrorRendering: true,
							htmlLabels: false, maxTextSize: 50000, maxEdges: 500, theme: 'neutral'
						});
						resolve(engine);
					} catch (error) { reject(error); }
				};
				bundle.onerror = () => reject(new Error('Cannot load ' + name));
				bundle.src = new URL(name + '.min.js', base);
				document.head.append(bundle);
			});
			loading.set(name, ready);
		}
		return loading.get(name);
	}

	async function render(root = document) {
		// In the import review, root is an inert template's DocumentFragment.
		const active = node => root.contains(node) && (root.nodeType === Node.DOCUMENT_FRAGMENT_NODE || node.isConnected);
		for (const code of root.querySelectorAll('pre > code.language-mermaid, code.language-math, code.language-math-display, code.language-katex')) {
			if (!active(code) || code.dataset.rendering) continue;
			code.dataset.rendering = 'true';
			const source = code.textContent.trim();
			const display = code.parentElement?.tagName === 'PRE';
			const target = display ? code.parentElement : code;
			const diagram = code.classList.contains('language-mermaid');
			let container;
			try {
				if (!diagram) {
					if (!source || source.length > 10000) throw new Error();
					const katex = await load('katex');
					if (!active(code)) continue;
					const math = document.createElement('span');
					katex.render(source, math, {
						displayMode: display || code.classList.contains('language-math-display'), trust: false, throwOnError: true, maxExpand: 1000, maxSize: 20
					});
					target.replaceWith(math);
					continue;
				}
				// Do not accept per-diagram configuration or interactive actions.
				if (!source || source.length > 50000 || /^---|%%\{|^\s*click\s/im.test(source)) throw new Error();
				const mermaid = await load('mermaid');
				if (!active(code)) continue;
				container = document.createElement('div');
				container.style.cssText = 'position:fixed;left:-100000px;top:0;visibility:hidden';
				document.body.append(container);
				const { svg } = await mermaid.render('ppDiagram' + ++sequence, source, container);
				if (!active(code)) continue;
				// An SVG image cannot execute scripts or access the page DOM.
				const image = document.createElement('img');
				image.className = 'pp-mermaid';
				image.alt = source;
				image.src = 'data:image/svg+xml;charset=utf-8,' + encodeURIComponent(svg);
				target.replaceWith(image);
			} catch {
				if (!active(code)) continue;
				const notice = document.createElement('small');
				notice.textContent = diagram
					? 'Could not render Mermaid. Check the diagram syntax and remove configuration or click actions.'
					: 'Could not render KaTeX. ';
				notice.setAttribute('role', 'status');
				target.before(notice);
			} finally {
				container?.remove();
			}
		}
	}

	window.PocketPressMarkdown = { render };
	if (!script.hasAttribute('data-manual')) {
		if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', () => render());
		else void render();
	}
})();
