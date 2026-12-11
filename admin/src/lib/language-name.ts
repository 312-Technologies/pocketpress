export function languageName(code: string, label?: string): string {
	const custom = label?.trim();
	if (custom && custom.toLowerCase() !== code.toLowerCase()) return custom;
	try {
		return new Intl.DisplayNames([code], { type: 'language' }).of(code) || code;
	} catch {
		return code;
	}
}
