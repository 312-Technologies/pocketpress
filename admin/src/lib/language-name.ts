export function languageName(code: string, label?: string): string {
	if (label && label.toLowerCase() !== code.toLowerCase()) return label;
	try {
		return new Intl.DisplayNames([code], { type: 'language' }).of(code) || code;
	} catch {
		return code;
	}
}
