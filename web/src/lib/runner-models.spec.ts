import { describe, expect, it } from 'vitest';
import { describeModels } from './runner-models.ts';
import type { RunnerModels } from './types.ts';

const info = (changes: Partial<RunnerModels> = {}): RunnerModels => ({
	connected: true,
	executor: 'runtime',
	models: ['gemini-pro', 'gemini-flash'],
	error: '',
	updated_at: '2026-12-19T10:00:00Z',
	...changes
});

describe('describeModels', () => {
	it('waits for the first answer', () => {
		expect(describeModels(null, '')).toEqual({
			text: 'Loading the models of the runner…',
			warn: false
		});
	});

	it('counts the models of a connected runner and explains the empty choice', () => {
		const { text, warn } = describeModels(info(), '');
		expect(text).toBe('2 models from the runner. Leave it empty to use the runner default.');
		expect(warn).toBe(false);
		expect(describeModels(info({ models: ['only'] }), '').text).toContain('1 model from');
	});

	it('accepts a model of the list, and warns about one outside it', () => {
		expect(describeModels(info(), 'gemini-pro').warn).toBe(false);
		const outside = describeModels(info(), ' nope ');
		expect(outside.warn).toBe(true);
		expect(outside.text).toContain('"nope" is not in the runner list');
	});

	it('knows the fixed list of Claude Code, and warns about a model of another provider', () => {
		const claude = info({ executor: 'claude', models: ['sonnet', 'opus', 'haiku'] });
		expect(describeModels(claude, 'opus').warn).toBe(false);
		const gemini = describeModels(claude, 'models/gemini-flash-lite-latest');
		expect(gemini.warn).toBe(true);
		expect(gemini.text).toContain('is not one of sonnet, opus, haiku');
		expect(gemini.text).toContain('full Claude model name');
	});

	it('shows the last known list when the runner is offline', () => {
		const { text, warn } = describeModels(info({ connected: false }), '');
		expect(text).toContain('No runner is connected: 2 models from the last time it connected');
		expect(warn).toBe(false);
	});

	it('says why the runner could not list, and still lets you type', () => {
		const failed = describeModels(info({ models: [], error: 'provider returned 401' }), '');
		expect(failed.warn).toBe(true);
		expect(failed.text).toBe(
			'The runner could not list the models: provider returned 401. Type the name instead.'
		);
		expect(describeModels(info({ models: [], error: 'x', connected: false }), '').text).toContain(
			'last time it connected, could not list'
		);
	});

	it('asks for the name when there is no list at all', () => {
		expect(describeModels(info({ models: [] }), '').text).toBe(
			'The runner offers no list: type the model name. Leave it empty to use the runner default.'
		);
		expect(
			describeModels(info({ models: [], updated_at: null, connected: false }), '').text
		).toContain('No runner has connected yet');
	});
});
