import { spawn, spawnSync } from 'node:child_process';
import { mkdtempSync, rmSync, statSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { api, expect, test } from './helpers.mjs';

const bin = fileURLToPath(new URL('../.bin/osamu', import.meta.url));
const server = 'http://127.0.0.1:8081';

test('a CLI entra com a chave, cadastra o clone e para quando a chave é revogada', async ({
	project
}) => {
	const home = mkdtempSync(join(tmpdir(), 'osamu-cli-'));
	const env = { PATH: process.env.PATH, HOME: home, OSAMU_HOME: home };
	const osamu = (...args) =>
		spawnSync(bin, args, { cwd: project.path, env, encoding: 'utf8', timeout: 15_000 });
	try {
		// Sem login, o comando explica o que fazer.
		const before = osamu('project', 'add');
		expect(before.status).not.toBe(0);
		expect(before.stderr).toContain('osamu login');

		const { id, key } = await api('POST', '/api-keys', { name: 'cli', expires_in_days: 30 });
		expect(osamu('login', '--server', server, '--key', 'osu_errada').status).not.toBe(0);
		const login = osamu('login', '--server', server, '--key', key, '--json');
		expect(login.status, login.stderr).toBe(0);
		expect(JSON.parse(login.stdout).user.email).toContain('@');
		expect(statSync(join(home, 'credentials')).mode & 0o777).toBe(0o600);

		// O projeto já existe no server: a CLI o reaproveita e anota o clone.
		const added = JSON.parse(osamu('project', 'add', '--json').stdout);
		expect(added).toMatchObject({ id: project.id, origin: project.origin, created: false });

		// Chave revogada: o runner não fica tentando, manda fazer login de novo.
		await api('DELETE', `/api-keys/${id}`);
		const runner = osamu('runner');
		expect(runner.status).not.toBe(0);
		expect(runner.stderr).toContain('osamu login');
	} finally {
		rmSync(home, { recursive: true, force: true });
	}
});

test('o curl do server instala o osamu, confere o checksum e o binário roda', async () => {
	const dir = mkdtempSync(join(tmpdir(), 'osamu-install-'));
	try {
		// O comando que a drawer mostra, de ponta a ponta, sem sudo e sem tocar no PATH.
		const run = spawnSync('sh', ['-c', `curl -fsSL ${server}/install.sh | sh`], {
			env: { PATH: process.env.PATH, HOME: dir, OSAMU_INSTALL_DIR: join(dir, 'bin') },
			encoding: 'utf8',
			timeout: 30_000
		});
		expect(run.status, run.stderr).toBe(0);
		expect(run.stdout + run.stderr).toContain('checking the checksum');
		const version = spawnSync(join(dir, 'bin', 'osamu'), ['--version'], { encoding: 'utf8' });
		expect(version.stdout).toContain('osamu version');

		// Um arquivo que o server não lista não sai.
		const other = await fetch(`${server}/downloads/..%2F.env`);
		expect(other.status).toBe(404);
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});

// Um cliente MCP mínimo: o protocolo é JSON-RPC, uma mensagem por linha, no stdin e no stdout.
function startMcp(env, cwd) {
	const child = spawn(bin, ['mcp'], { cwd, env, stdio: ['pipe', 'pipe', 'pipe'] });
	const pending = new Map();
	let buffer = '';
	let nextId = 1;
	child.stdout.on('data', (chunk) => {
		buffer += chunk;
		let end;
		while ((end = buffer.indexOf('\n')) >= 0) {
			const line = buffer.slice(0, end);
			buffer = buffer.slice(end + 1);
			if (!line.trim()) continue;
			const message = JSON.parse(line);
			pending.get(message.id)?.(message);
		}
	});
	const request = (method, params) =>
		new Promise((resolve, reject) => {
			const id = nextId++;
			const timer = setTimeout(() => reject(new Error(`${method}: sem resposta`)), 15_000);
			pending.set(id, (message) => {
				clearTimeout(timer);
				resolve(message);
			});
			child.stdin.write(JSON.stringify({ jsonrpc: '2.0', id, method, params }) + '\n');
		});
	return {
		async init() {
			const ready = await request('initialize', {
				protocolVersion: '2025-03-26',
				capabilities: {},
				clientInfo: { name: 'e2e', version: '1' }
			});
			child.stdin.write(
				JSON.stringify({ jsonrpc: '2.0', method: 'notifications/initialized' }) + '\n'
			);
			return ready.result;
		},
		tools: async () => (await request('tools/list', {})).result.tools,
		// Devolve o conteúdo estruturado, ou lança com o texto do erro da ferramenta.
		async call(name, args = {}) {
			const { result, error } = await request('tools/call', { name, arguments: args });
			if (error) throw new Error(error.message);
			if (result.isError) throw new Error(result.content.map((c) => c.text).join(' '));
			return result.structuredContent;
		},
		close: () => child.kill()
	};
}

test('osamu mcp cria, move e mostra cards contra o server de verdade', async ({ project }) => {
	const home = mkdtempSync(join(tmpdir(), 'osamu-mcp-'));
	const env = { PATH: process.env.PATH, HOME: home, OSAMU_HOME: home };
	let mcp;
	try {
		const name = `mcp-${Date.now()}`;
		const board = await api('POST', '/boards', { name });
		await api('POST', `/boards/${board.id}/columns`, { name: 'Todo' });
		await api('POST', `/boards/${board.id}/columns`, { name: 'Done' });
		const { key } = await api('POST', '/api-keys', { name: 'mcp', expires_in_days: 1 });
		const login = spawnSync(bin, ['login', '--server', server, '--key', key], {
			env,
			encoding: 'utf8'
		});
		expect(login.status, login.stderr).toBe(0);

		mcp = startMcp(env, project.path);
		expect((await mcp.init()).serverInfo.name).toBe('osamu');
		const names = (await mcp.tools()).map((t) => t.name);
		expect(names).toEqual(expect.arrayContaining(['get_board', 'create_card', 'move_card']));
		expect(names.some((n) => n.includes('delete'))).toBe(false);

		// O quadro vai por nome; o projeto é o do repositório onde o assistente foi aberto (aqui, o clone
		// do projeto), sem ninguém dizer qual; a coluna padrão é a primeira.
		const created = await mcp.call('create_card', {
			title: 'Fix login',
			description: 'the form breaks',
			board: name
		});
		expect(created).toMatchObject({
			card: { title: 'Fix login', description: 'the form breaks', status: 'idle' },
			board: { name },
			column: { name: 'Todo' },
			project: { name: project.name },
			last_run: null
		});
		const id = created.card.id;

		const moved = await mcp.call('move_card', { card_id: id, column: 'next' });
		expect(moved.column.name).toBe('Done');
		expect((await mcp.call('get_card', { card_id: id })).column.name).toBe('Done');

		const view = await mcp.call('get_board', { board: name });
		expect(view.columns.find((c) => c.name === 'Done').cards.map((c) => c.id)).toEqual([id]);

		// A tela vê o mesmo card, na coluna para onde o MCP o levou.
		const screen = await api('GET', `/boards/${board.id}`);
		expect(screen.columns.find((c) => c.name === 'Done').cards.map((c) => c.id)).toEqual([id]);

		// Erros chegam ao assistente com as opções, sem derrubar o servidor.
		await expect(mcp.call('move_card', { card_id: id, column: 'Review' })).rejects.toThrow(
			/options: .*"Todo"/
		);
		await expect(mcp.call('get_card', { card_id: 999999 })).rejects.toThrow(/not found/);
		expect((await mcp.call('runner_status')).models).toBeDefined();
	} finally {
		mcp?.close();
		rmSync(home, { recursive: true, force: true });
	}
});
