import { describe, expect, it } from 'vitest';
import {
	buildRows,
	formatChoice,
	initialActive,
	isChosen,
	moveActive,
	optionsOf,
	parseChoice,
	type Group
} from './combobox.ts';

const groups: Group[] = [
	{ name: 'claude', label: 'claude', hint: 'Claude Code', options: ['sonnet', 'opus'] },
	{
		name: 'gemini',
		label: 'gemini (default)',
		hint: 'model API',
		options: ['models/flash', 'opus-like']
	}
];

const labels = (rows: ReturnType<typeof buildRows>) =>
	rows.map((row) => (row.kind === 'group' ? `# ${row.label}` : row.option));

describe('combobox', () => {
	it('shows every group and option when it opens, even with a value chosen', () => {
		expect(labels(buildRows(groups, 'sonnet', false))).toEqual([
			'# claude',
			'sonnet',
			'opus',
			'# gemini (default)',
			'models/flash',
			'opus-like'
		]);
	});

	it('filters across groups by model or by provider › model, dropping empty groups', () => {
		expect(labels(buildRows(groups, ' OPUS ', true))).toEqual([
			'# claude',
			'opus',
			'# gemini (default)',
			'opus-like'
		]);
		expect(labels(buildRows(groups, 'gemini › models', true))).toEqual([
			'# gemini (default)',
			'models/flash'
		]);
		expect(buildRows(groups, 'xyz', true)).toEqual([]);
		expect(buildRows(groups, '', true)).toHaveLength(6);
	});

	it('shows a group without label as a plain list', () => {
		const flat: Group[] = [{ name: '', label: '', hint: '', options: ['a', 'b'] }];
		expect(labels(buildRows(flat, '', false))).toEqual(['a', 'b']);
	});

	it('numbers only the options, so the keyboard skips the headers', () => {
		const rows = buildRows(groups, '', false);
		expect(optionsOf(rows).map((row) => row.index)).toEqual([0, 1, 2, 3]);
		expect(optionsOf(rows).map((row) => row.option)).toEqual([
			'sonnet',
			'opus',
			'models/flash',
			'opus-like'
		]);
	});

	it('opens with the current choice highlighted, if it is in the list', () => {
		const rows = buildRows(groups, '', false);
		expect(initialActive(rows, { provider: 'gemini', model: 'models/flash' })).toBe(2);
		expect(initialActive(rows, { provider: '', model: 'opus' })).toBe(1);
		expect(initialActive(rows, { provider: 'gemini', model: 'opus' })).toBe(-1);
		expect(initialActive(rows, { provider: '', model: 'inventado' })).toBe(-1);
		expect(initialActive(rows, { provider: '', model: '' })).toBe(-1);
		const [first] = optionsOf(rows);
		expect(isChosen(first, { provider: 'claude', model: ' sonnet ' })).toBe(true);
	});

	it('writes and reads the text of a choice', () => {
		expect(formatChoice({ provider: 'gemini', model: 'models/flash' })).toBe(
			'gemini › models/flash'
		);
		expect(formatChoice({ provider: '', model: 'opus' })).toBe('opus');
		expect(formatChoice({ provider: '', model: '' })).toBe('');
		const names = ['claude', 'gemini'];
		expect(parseChoice('gemini › models/flash', names)).toEqual({
			provider: 'gemini',
			model: 'models/flash'
		});
		expect(parseChoice(' opus ', names)).toEqual({ provider: '', model: 'opus' });
		expect(parseChoice('outro › opus', names)).toEqual({ provider: '', model: 'outro › opus' });
		expect(parseChoice('', names)).toEqual({ provider: '', model: '' });
	});

	it('moves with the arrows and wraps around', () => {
		expect(moveActive(-1, 1, 3)).toBe(0);
		expect(moveActive(-1, -1, 3)).toBe(2);
		expect(moveActive(2, 1, 3)).toBe(0);
		expect(moveActive(0, -1, 3)).toBe(2);
		expect(moveActive(0, 1, 0)).toBe(-1);
	});
});
