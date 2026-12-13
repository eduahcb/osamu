import { describe, expect, it } from 'vitest';
import { boardQuery, pageFrom } from './board-query.ts';

describe('boardQuery', () => {
	it('omite o que é padrão', () => {
		expect(boardQuery('', 1)).toBe('');
		expect(boardQuery('a b&c', 1)).toBe('?q=a+b%26c');
		expect(boardQuery('', 3)).toBe('?page=3');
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
