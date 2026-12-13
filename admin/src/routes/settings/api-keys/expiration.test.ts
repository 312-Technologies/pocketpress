import { describe, expect, it } from 'vitest';
import { expirationFor } from './expiration';

describe('API key expiration', () => {
	it.each([1, 7, 30])('keeps %i full days from creation', days => {
		const now = new Date('2027-03-27T15:00:00Z');
		expect(expirationFor(days + 'd', now)).toBe(new Date(now.getTime() + days * 86_400_000).toISOString());
	});
	it.each([
		['3m', new Date(2026, 0, 31, 12), new Date(2026, 3, 30, 12)],
		['6m', new Date(2027, 7, 31, 12), new Date(2028, 1, 29, 12)],
		['1y', new Date(2028, 1, 29, 12), new Date(2029, 1, 28, 12)]
	] as const)('clamps %s to the target month', (value, now, expected) => {
		expect(expirationFor(value, now)).toBe(expected.toISOString());
	});
	it('only omits expiration for Never', () => {
		expect(expirationFor('never')).toBeUndefined();
		expect(() => expirationFor('invalid')).toThrow();
	});
});
