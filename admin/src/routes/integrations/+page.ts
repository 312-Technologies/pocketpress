import { redirect } from '@sveltejs/kit';
import type { PageLoad } from './$types';

export const load: PageLoad = ({ url }) => {
	const form = url.searchParams.get('form');
	if (form) redirect(307, '/settings/email?form=' + encodeURIComponent(form));
};
