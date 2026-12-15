import { describe, expect, it } from 'vitest';
import { nextWarning, setupSteps } from './setup.ts';

const states = (project: number, skill: number, agent: number, board: number) =>
	setupSteps({ project, skill, agent, board }).map((step) => step.state);

describe('setupSteps', () => {
	it('aponta o primeiro passo que falta', () => {
		expect(states(0, 0, 0, 0)).toEqual(['now', 'optional', 'next', 'next']);
		expect(states(1, 2, 0, 0)).toEqual(['done', 'done', 'now', 'next']);
		expect(states(1, 0, 1, 0)).toEqual(['done', 'optional', 'done', 'now']);
	});
});

describe('nextWarning', () => {
	const none = new Set<string>();

	it('avisa uma coisa por vez, na ordem de importância', () => {
		expect(nextWarning({ project: 0, agent: 0, skill: 0 }, none)?.id).toBe('project');
		expect(nextWarning({ project: 1, agent: 0, skill: 0 }, none)?.id).toBe('agent');
		expect(nextWarning({ project: 1, agent: 1, skill: 0 }, none)?.id).toBe('skill');
		expect(nextWarning({ project: 1, agent: 1, skill: 2 }, none)).toBeUndefined();
	});

	it('não repete o que você fechou', () => {
		const counts = { project: 1, agent: 0, skill: 0 };
		expect(nextWarning(counts, new Set(['agent']))?.id).toBe('skill');
		expect(nextWarning(counts, new Set(['agent', 'skill']))).toBeUndefined();
	});
});
