export const expirationOptions = [
	{ value: '1d', label: '1 day', days: 1 },
	{ value: '7d', label: '7 days', days: 7 },
	{ value: '30d', label: '30 days', days: 30 },
	{ value: '3m', label: '3 months', months: 3 },
	{ value: '6m', label: '6 months', months: 6 },
	{ value: '1y', label: '1 year', months: 12 },
	{ value: 'never', label: 'Never' }
];

// Calculate at submission so time spent editing permissions doesn't shorten the key's lifetime.
export function expirationFor(value: string, now = new Date()): string | undefined {
	const option = expirationOptions.find(item => item.value === value);
	if (!option) throw new Error('Choose an expiration.');
	if (option.days) return new Date(now.getTime() + option.days * 86_400_000).toISOString();
	if (!option.months) return undefined;

	// Clamp to the last day of the target month, including February in leap years.
	const end = new Date(now);
	end.setMonth(end.getMonth() + option.months + 1, 0);
	end.setDate(Math.min(now.getDate(), end.getDate()));
	return end.toISOString();
}
