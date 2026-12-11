import { redirect } from '@sveltejs/kit';
import type { PageLoad } from './$types';

// Keep previously shared template links out of the regular draft editor.
export const load: PageLoad = ({ url }) => {
	const template = url.searchParams.get('template');
	if (template) redirect(307, '/templates/page/' + encodeURIComponent(template));
};
