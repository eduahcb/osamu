import { describe, expect, it } from 'vitest';
import { initialActive, moveActive, visibleOptions } from './combobox.ts';

const options = ['sonnet', 'opus', 'haiku'];

describe('combobox', () => {
	it('shows every option when it opens, even with a value chosen', () => {
		expect(visibleOptions(options, 'sonnet', false)).toEqual(options);
	});

	it('filters only after the person types, ignoring case and spaces around', () => {
		expect(visibleOptions(options, ' ON ', true)).toEqual(['sonnet']);
		expect(visibleOptions(options, 'xyz', true)).toEqual([]);
		expect(visibleOptions(options, '', true)).toEqual(options);
	});

	it('opens with the current value highlighted, if it is in the list', () => {
		expect(initialActive(options, 'opus')).toBe(1);
		expect(initialActive(options, 'models/gemini')).toBe(-1);
		expect(initialActive(options, '')).toBe(-1);
	});

	it('moves with the arrows and wraps around', () => {
		expect(moveActive(-1, 1, 3)).toBe(0);
		expect(moveActive(-1, -1, 3)).toBe(2);
		expect(moveActive(2, 1, 3)).toBe(0);
		expect(moveActive(0, -1, 3)).toBe(2);
		expect(moveActive(0, 1, 0)).toBe(-1);
	});
});
