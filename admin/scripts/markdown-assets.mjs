// The same versioned npm assets back the admin preview and consuming sites.
// No CDN or network requests to third parties are needed to render a post.
import { copyFileSync, cpSync, mkdirSync } from 'node:fs';
import { createRequire } from 'node:module';
import { dirname, join } from 'node:path';

const resolve = createRequire(import.meta.url).resolve;
const dir = 'static/pp-render';
mkdirSync(dir, { recursive: true });
for (const [pkg, file] of [['mermaid', 'mermaid.min.js'], ['katex', 'katex.min.js'], ['katex', 'katex.min.css']]) {
	copyFileSync(resolve(pkg + '/dist/' + file), join(dir, file));
}
for (const pkg of ['mermaid', 'katex']) {
	copyFileSync(resolve(pkg + '/LICENSE'), join(dir, pkg + '-LICENSE.txt'));
}
cpSync(join(dirname(resolve('katex/dist/katex.min.css')), 'fonts'), join(dir, 'fonts'), { recursive: true });
