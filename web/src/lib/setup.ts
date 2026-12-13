/** Um passo até um agente conseguir trabalhar no primeiro card. */
export interface Step {
	id: 'repository' | 'skill' | 'agent' | 'board';
	title: string;
	detail: string;
	/** "now" é o próximo que você precisa fazer. */
	state: 'done' | 'now' | 'optional' | 'next';
	count: number;
}

type Counts = Record<Step['id'], number>;

const text: [Step['id'], string, string][] = [
	[
		'repository',
		'Add a repository',
		'A git folder on this machine. Cards work on it in a separate branch.'
	],
	['skill', 'Write a skill', 'Instructions an agent reads when it needs them. Optional.'],
	['agent', 'Create an agent', 'Pick a model, permissions and instructions.'],
	['board', 'Create a board', 'Add columns and give one of them your agent.']
];

export function setupSteps(counts: Counts): Step[] {
	let current = false;
	return text.map(([id, title, detail]) => {
		const count = counts[id];
		let state: Step['state'] = 'done';
		if (count === 0) {
			state = id === 'skill' ? 'optional' : current ? 'next' : 'now';
			if (id !== 'skill') current = true;
		}
		return { id, title, detail, state, count };
	});
}

/** Skills são opcionais: não seguram o fim da configuração. */
export const setupDone = (steps: Step[]) =>
	steps.every((step) => step.state === 'done' || step.state === 'optional');
