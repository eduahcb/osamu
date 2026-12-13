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

export interface Warning {
	id: 'repository' | 'agent' | 'skill';
	message: string;
	action: string;
	path: '/repositories' | '/agents' | '/skills';
}

// Na ordem de importância: sem repositório não há card; sem agente nada roda.
const warnings: Warning[] = [
	{
		id: 'repository',
		message: 'No repository yet: cards need one.',
		action: 'Add repository',
		path: '/repositories'
	},
	{
		id: 'agent',
		message: 'No agent yet: columns cannot run anything.',
		action: 'Create agent',
		path: '/agents'
	},
	{
		id: 'skill',
		message: 'No skill yet: agents work better with one.',
		action: 'Write a skill',
		path: '/skills'
	}
];

/** O primeiro aviso que ainda vale e que você não fechou. */
export const nextWarning = (
	counts: Record<Warning['id'], number>,
	dismissed: ReadonlySet<string>
) => warnings.find((warning) => counts[warning.id] === 0 && !dismissed.has(warning.id));
