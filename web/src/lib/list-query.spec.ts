import { describe, expect, it } from 'vitest';
import { listQuery, pageFrom } from './list-query.ts';

describe('listQuery', () => {
	it('omite o que é padrão', () => {
		expect(listQuery('', 1)).toBe('');
		expect(listQuery('a b&c', 1)).toBe('?q=a+b%26c');
		expect(listQuery('', 3)).toBe('?page=3');
	});

	it.each([
		[null, 1],
		['2', 2],
		['0', 1],
		['-1', 1],
		['1.5', 1],
		['x', 1],
		['99999999', 1]
	])('pageFrom(%s) → %s', (value, expected) => {
		expect(pageFrom(value)).toBe(expected);
	});
});
