import { describe, expect, it } from 'vitest';
import { setupSteps } from './setup.ts';

const states = (repository: number, skill: number, agent: number, board: number) =>
	setupSteps({ repository, skill, agent, board }).map((step) => step.state);

describe('setupSteps', () => {
	it('aponta o primeiro passo que falta', () => {
		expect(states(0, 0, 0, 0)).toEqual(['now', 'optional', 'next', 'next']);
		expect(states(1, 2, 0, 0)).toEqual(['done', 'done', 'now', 'next']);
		expect(states(1, 0, 1, 0)).toEqual(['done', 'optional', 'done', 'now']);
	});
});
