import { describe, expect, it } from 'vitest';
import { ago } from './time.ts';

describe('ago', () => {
	const now = Date.parse('2026-01-10T12:00:00Z');

	it.each([
		['2026-01-10T12:00:30Z', 'now'],
		['2026-01-10T11:59:30Z', 'now'],
		['2026-01-10T11:48:00Z', '12 min'],
		['2026-01-10T09:00:00Z', '3 h'],
		['2026-01-08T12:00:00Z', '2 d']
	])('%s → %s', (iso, expected) => {
		expect(ago(iso, now)).toBe(expected);
	});
});
