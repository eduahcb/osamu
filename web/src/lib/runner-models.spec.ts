import { describe, expect, it } from 'vitest';
import { describeModels, providersOf, typeHint } from './runner-models.ts';
import type { ProviderModels, RunnerModels } from './types.ts';

const gemini: ProviderModels = {
	name: 'gemini',
	type: 'openai-compatible',
	models: ['gemini-pro', 'gemini-flash'],
	error: ''
};
const claude: ProviderModels = {
	name: 'claude',
	type: 'claude-code',
	models: ['sonnet', 'opus', 'haiku'],
	error: ''
};

const info = (changes: Partial<RunnerModels> = {}): RunnerModels => ({
	connected: true,
	executor: 'runtime',
	models: gemini.models,
	error: '',
	updated_at: '2026-12-19T10:00:00Z',
	providers: [gemini, claude],
	default: 'gemini',
	...changes
});

const pick = (model: string, provider = '') => ({ provider, model });

describe('describeModels', () => {
	it('waits for the first answer', () => {
		expect(describeModels(null, pick(''))).toEqual({
			text: 'Loading the models of the runner…',
			warn: false
		});
	});

	it('counts the models of the runner and explains the empty choice', () => {
		const { text, warn } = describeModels(info(), pick(''));
		expect(text).toBe('5 models from the runner. Leave it empty to use the runner default.');
		expect(warn).toBe(false);
		const one = info({ providers: [{ ...gemini, models: ['only'] }] });
		expect(describeModels(one, pick('')).text).toContain('1 model from');
	});

	it('warns when the provider of the column is not on the runner', () => {
		const { text, warn } = describeModels(info(), pick('x', 'groq'));
		expect(warn).toBe(true);
		expect(text).toBe(
			'Provider "groq" is not on the runner: runs of this column fail until you add it there (osamu provider add groq) or pick another.'
		);
	});

	it('warns with the error of the chosen provider', () => {
		const broken = info({
			providers: [{ ...gemini, models: [], error: 'provider returned 401' }, claude]
		});
		const { text, warn } = describeModels(broken, pick('x', 'gemini'));
		expect(warn).toBe(true);
		expect(text).toBe(
			'"gemini" could not list its models: provider returned 401. Type the name instead.'
		);
		// Outro provedor, sem erro, segue normal.
		expect(describeModels(broken, pick('opus', 'claude')).warn).toBe(false);
	});

	it('warns about a model that is in no list', () => {
		expect(describeModels(info(), pick('gemini-pro')).warn).toBe(false);
		const outside = describeModels(info(), pick(' nope '));
		expect(outside.warn).toBe(true);
		expect(outside.text).toContain('"nope" is not in any provider list');
		const wrong = describeModels(info(), pick('gemini-pro', 'claude'));
		expect(wrong.warn).toBe(true);
	});

	it('knows the fixed list of Claude Code, and warns about a model of another provider', () => {
		expect(describeModels(info(), pick('opus', 'claude')).warn).toBe(false);
		const other = describeModels(info(), pick('models/gemini-flash-lite-latest', 'claude'));
		expect(other.warn).toBe(true);
		expect(other.text).toContain('is not one of sonnet, opus, haiku');
		expect(other.text).toContain('full Claude model name');
		const asDefault = info({ default: 'claude', providers: [claude] });
		expect(describeModels(asDefault, pick('nope')).text).toContain('full Claude model name');
	});

	it('says which provider wins when two offer the model and none was picked', () => {
		const both = info({ providers: [gemini, { ...claude, models: ['gemini-pro'] }] });
		const { text, warn } = describeModels(both, pick('gemini-pro'));
		expect(warn).toBe(false);
		expect(text).toContain('offered by gemini and claude');
		expect(text).toContain('default provider (gemini) will be used');
		expect(describeModels(both, pick('gemini-pro', 'claude')).text).not.toContain('offered by');
	});

	it('shows the last known list when the runner is offline', () => {
		const { text, warn } = describeModels(info({ connected: false }), pick(''));
		expect(text).toContain('No runner is connected: 5 models from the last time it connected');
		expect(warn).toBe(false);
	});

	it('says why the runner could not list, and still lets you type', () => {
		const failed = info({ providers: [{ ...gemini, models: [], error: 'provider returned 401' }] });
		const { text, warn } = describeModels(failed, pick(''));
		expect(warn).toBe(true);
		expect(text).toContain('provider returned 401');
		expect(text).toContain('Type the name instead');
	});

	it('asks for the name when there is no list at all', () => {
		const empty = info({ providers: [{ ...claude, models: [] }], models: [] });
		expect(describeModels(empty, pick('')).text).toBe(
			'The runner offers no list: type the model name. Leave it empty to use the runner default.'
		);
		const never = info({ providers: [], models: [], updated_at: null, connected: false });
		expect(describeModels(never, pick('')).text).toContain('No runner has connected yet');
	});

	it('falls back to the default provider fields of an older server', () => {
		const older = info({ providers: [], default: '' });
		expect(providersOf(older)).toHaveLength(1);
		expect(describeModels(older, pick('gemini-pro')).warn).toBe(false);
		expect(describeModels(older, pick('nope')).warn).toBe(true);
	});
});

describe('typeHint', () => {
	it('names the kinds of provider', () => {
		expect(typeHint('claude-code')).toBe('Claude Code');
		expect(typeHint('openai-compatible')).toBe('model API');
	});
});
