export function languageName(code: string, label?: string): string {
	const custom = label?.trim();
	if (custom && custom.toLowerCase() !== code.toLowerCase()) return custom;
	try {
		return new Intl.DisplayNames([code], { type: 'language' }).of(code) || code;
	} catch {
		return code;
	}
}

export function languageFlag(code: string): string {
	try {
		const locale = new Intl.Locale(code);
		const region = locale.region || (locale.language === 'en' ? 'GB' : locale.maximize().region);
		if (region && /^[A-Z]{2}$/.test(region) && region !== 'ZZ') {
			return String.fromCodePoint(...Array.from(region, letter => 0x1f1e6 + letter.charCodeAt(0) - 65));
		}
	} catch { /* Older installations may contain a custom tag without a region. */ }
	return '🌐';
}
