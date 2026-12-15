/** Um passo até um agente conseguir trabalhar no primeiro card. */
export interface Step {
	id: 'project' | 'skill' | 'agent' | 'board';
	title: string;
	detail: string;
	/** "now" é o próximo que você precisa fazer. */
	state: 'done' | 'now' | 'optional' | 'next';
	count: number;
}

type Counts = Record<Step['id'], number>;

const text: [Step['id'], string, string][] = [
	[
		'project',
		'Add a project',
		'A git repository, by its URL. Cards work on a local clone in a separate branch.'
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
	id: 'project' | 'agent' | 'skill';
	message: string;
	action: string;
	path: '/projects' | '/agents' | '/skills';
}

// Na ordem de importância: sem projeto não há card; sem agente nada roda.
const warnings: Warning[] = [
	{
		id: 'project',
		message: 'No project yet: cards need one.',
		action: 'Add project',
		path: '/projects'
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
