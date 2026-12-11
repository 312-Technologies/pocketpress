// Keep only asset URLs in the post list bundle. The browser fetches each visible flag once.
const flags = import.meta.glob<string>('./[a-z][a-z].svg', {
	base: '/node_modules/circle-flags/flags',
	query: '?url&no-inline',
	import: 'default',
	eager: true
});

export function languageFlag(code: string): string {
	try {
		const locale = new Intl.Locale(code);
		const region = locale.region ?? (locale.language === 'en' ? 'GB' : locale.maximize().region);
		const flag = region && flags[`./${region.toLowerCase()}.svg`];
		if (flag) return flag;
	} catch {
		// Older installations may contain custom language tags.
	}
	return flags['./xx.svg'];
}
