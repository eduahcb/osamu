// Cada função de recurso: método, caminho e corpo que o server espera.
import { API_URL } from '$app/env/public';
import { afterEach, describe, expect, it, vi } from 'vitest';
import * as apiKeys from './api-keys.ts';
import * as agents from './agents.ts';
import * as artifacts from './artifacts.ts';
import * as boards from './boards.ts';
import * as cards from './cards.ts';
import * as columns from './columns.ts';
import * as projects from './projects.ts';
import * as runs from './runs.ts';
import * as skills from './skills.ts';

afterEach(() => vi.unstubAllGlobals());

function server(body: unknown) {
	const fetch = vi
		.fn<typeof globalThis.fetch>()
		.mockImplementation(() => Promise.resolve(new Response(JSON.stringify(body))));
	vi.stubGlobal('fetch', fetch);
	return fetch;
}

const skill = { name: 's', description: 'd', body: 'b', references: [] };
const agent = {
	name: 'a',
	description: 'd',
	instructions: 'i',
	tools: ['read'],
	skill_ids: []
};
const config = {
	agent_id: 1,
	produces: 'Plano',
	advance: 'auto' as const,
	provider: 'gemini',
	model: 'forte'
};

const writes: [string, () => Promise<unknown>, string, string, unknown?][] = [
	['create skill', () => skills.saveSkill(skill), 'POST', '/skills', skill],
	['update skill', () => skills.saveSkill(skill, 3), 'PUT', '/skills/3', skill],
	['delete skill', () => skills.deleteSkill(3), 'DELETE', '/skills/3'],
	['create agent', () => agents.saveAgent(agent), 'POST', '/agents', agent],
	['update agent', () => agents.saveAgent(agent, 4), 'PUT', '/agents/4', agent],
	['delete agent', () => agents.deleteAgent(4), 'DELETE', '/agents/4'],
	['move column', () => columns.moveColumn(2, 0), 'POST', '/columns/2/move', { position: 0 }],
	['create column', () => columns.createColumn(1, 'c'), 'POST', '/boards/1/columns', { name: 'c' }],
	['rename column', () => columns.renameColumn(2, 'n'), 'PATCH', '/columns/2', { name: 'n' }],
	['configure column', () => columns.configureColumn(2, config), 'PUT', '/columns/2/agent', config],
	[
		'create card',
		() => cards.createCard(2, 't', 9, 'd'),
		'POST',
		'/columns/2/cards',
		{ title: 't', project_id: 9, description: 'd' }
	],
	['update card', () => cards.updateCard(5, { title: 'x' }), 'PATCH', '/cards/5', { title: 'x' }],
	['publish card', () => cards.publishCard(5), 'POST', '/cards/5/publish', {}],
	['delete card', () => cards.deleteCard(5), 'DELETE', '/cards/5'],
	['cancel run', () => runs.cancelRun(6), 'POST', '/runs/6/cancel', {}],
	['approve run', () => runs.approveRun(6), 'POST', '/runs/6/approve', {}],
	[
		'request changes',
		() => runs.requestChanges(6, 'mais'),
		'POST',
		'/runs/6/request-changes',
		{ comment: 'mais' }
	],
	[
		'save artifact',
		() => artifacts.saveArtifact(5, 'Meu plano', 'c'),
		'PUT',
		'/cards/5/artifacts/Meu%20plano',
		{ content: 'c' }
	],
	['revoke api key', () => apiKeys.revokeApiKey(7), 'DELETE', '/api-keys/7'],
	['delete project', () => projects.deleteProject(9), 'DELETE', '/projects/9'],
	[
		'create project',
		() => projects.createProject({ origin: 'git@github.com:o/r.git' }),
		'POST',
		'/projects',
		{ origin: 'git@github.com:o/r.git' }
	]
];

describe('writes', () => {
	it.each(writes)('%s', async (_name, call, method, path, body) => {
		const fetch = server({});
		await call();
		const [url, init] = fetch.mock.calls[0];
		expect(url).toBe(`${API_URL}/api${path}`);
		expect(init?.method).toBe(method);
		expect(init?.body).toBe(body === undefined ? undefined : JSON.stringify(body));
	});

	it('creates an api key and returns the secret', async () => {
		const created = {
			id: 1,
			name: 'laptop',
			last4: 'abcd',
			expires_at: null,
			revoked_at: null,
			last_used_at: null,
			created_at: '2026-01-10T12:00:00Z',
			key: 'osu_secret'
		};
		const fetch = server(created);
		const input = { name: 'laptop', expires_in_days: null };
		await expect(apiKeys.createApiKey(input)).resolves.toEqual(created);
		expect(fetch.mock.calls[0][1]?.body).toBe(JSON.stringify(input));
	});

	it('returns the board that was created', async () => {
		const created = { id: 1, name: 'b', created_at: '2026-01-10T12:00:00Z' };
		server(created);
		await expect(boards.createBoard('b')).resolves.toEqual(created);
	});
});

const reads: [string, () => Promise<unknown>, string][] = [
	['api keys', () => apiKeys.listApiKeys(), '/api-keys'],
	['projects', () => projects.listProjects(), '/projects'],
	['skills', () => skills.listSkills(), '/skills'],
	['agents', () => agents.listAgents(), '/agents'],
	['artifacts', () => artifacts.listArtifacts(5), '/cards/5/artifacts'],
	['runs', () => runs.listRuns(5), '/cards/5/runs']
];

describe('reads', () => {
	it.each(reads)('lists %s', async (_name, call, path) => {
		const fetch = server([]);
		await expect(call()).resolves.toEqual([]);
		expect(fetch.mock.calls[0][0]).toBe(`${API_URL}/api${path}`);
	});

	it('searches skills', async () => {
		const page = { items: [], total: 0, page: 1, page_size: 10 };
		const fetch = server(page);
		await expect(skills.searchSkills({ q: 'plano' })).resolves.toEqual(page);
		expect(fetch.mock.calls[0][0]).toBe(`${API_URL}/api/skills/search?q=plano`);
	});

	it('searches agents', async () => {
		const page = { items: [], total: 0, page: 1, page_size: 10 };
		const fetch = server(page);
		await expect(agents.searchAgents({ page: 2 })).resolves.toEqual(page);
		expect(fetch.mock.calls[0][0]).toBe(`${API_URL}/api/agents/search?page=2`);
	});

	it('searches projects', async () => {
		const page = { items: [], total: 0, page: 1, page_size: 10 };
		const fetch = server(page);
		await expect(projects.searchProjects({ q: 'api' })).resolves.toEqual(page);
		expect(fetch.mock.calls[0][0]).toBe(`${API_URL}/api/projects/search?q=api`);
	});

	it('lists boards with search and page', async () => {
		const page = { items: [], total: 0, page: 2, page_size: 10 };
		const fetch = server(page);
		await expect(boards.listBoards({ q: 'loja', page: 2 })).resolves.toEqual(page);
		expect(fetch.mock.calls[0][0]).toBe(`${API_URL}/api/boards?q=loja&page=2`);
	});

	it('loads a board view', async () => {
		const view = {
			board: { id: 1, name: 'b', created_at: '2026-01-10T12:00:00Z' },
			columns: [],
			runs: [],
			usage: [{ card_id: 2, tokens: 1200 }]
		};
		server(view);
		await expect(boards.getBoard('1')).resolves.toEqual(view);
	});
});

class FakeEventSource {
	static last: FakeEventSource;
	listeners = new Map<string, (message: { data: string }) => void>();
	closed = false;

	constructor(readonly url: string) {
		FakeEventSource.last = this;
	}
	addEventListener(name: string, listener: (message: { data: string }) => void) {
		this.listeners.set(name, listener);
	}
	close() {
		this.closed = true;
	}
	emit(name: string, data: unknown) {
		this.listeners.get(name)!({ data: JSON.stringify(data) });
	}
}

describe('streams', () => {
	it('delivers the runner state', () => {
		vi.stubGlobal('EventSource', FakeEventSource);
		const states: boolean[] = [];
		const close = runs.streamState((state) => states.push(state.runner_connected));

		FakeEventSource.last.emit('state', { runner_connected: true });
		close();
		expect(FakeEventSource.last.url).toBe(`${API_URL}/api/stream`);
		expect(states).toEqual([true]);
		expect(FakeEventSource.last.closed).toBe(true);
	});

	it('delivers the log and stops at the end', () => {
		vi.stubGlobal('EventSource', FakeEventSource);
		const ids: number[] = [];
		const close = runs.streamRun(6, (event) => ids.push(event.id));

		FakeEventSource.last.emit('log', { id: 1, data: { kind: 'message' } });
		FakeEventSource.last.emit('end', {});
		expect(ids).toEqual([1]);
		expect(FakeEventSource.last.closed).toBe(true);
		close();
	});
});
