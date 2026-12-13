import { describe, expect, it } from 'vitest';
import { setupDone, setupSteps } from './setup.ts';

const states = (repository: number, skill: number, agent: number, board: number) =>
	setupSteps({ repository, skill, agent, board }).map((step) => step.state);

describe('setupSteps', () => {
	it('aponta o primeiro passo que falta', () => {
		expect(states(0, 0, 0, 0)).toEqual(['now', 'optional', 'next', 'next']);
		expect(states(1, 2, 0, 0)).toEqual(['done', 'done', 'now', 'next']);
		expect(states(1, 0, 1, 0)).toEqual(['done', 'optional', 'done', 'now']);
	});

	it('termina sem precisar de skill', () => {
		expect(setupDone(setupSteps({ repository: 1, skill: 0, agent: 1, board: 1 }))).toBe(true);
		expect(setupDone(setupSteps({ repository: 1, skill: 1, agent: 0, board: 1 }))).toBe(false);
	});
});
