import type { PageLoad } from './$types';

export const load: PageLoad = ({ params }) => ({ locale: params.locale });
