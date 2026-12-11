import { error } from '@sveltejs/kit';
import type { PageLoad } from './$types';

export const load = (({ params }) => {
	const { kind, id } = params;
	if (kind !== 'post' && kind !== 'page') error(404, 'Unknown template type.');
	return { kind, id } as const;
}) satisfies PageLoad;
