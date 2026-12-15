import { spawnSync } from 'node:child_process';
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

test('osamu card cria, move, mostra e lista contra o server de verdade', async ({ project }) => {
	const home = mkdtempSync(join(tmpdir(), 'osamu-card-'));
	const env = { PATH: process.env.PATH, HOME: home, OSAMU_HOME: home };
	const osamu = (...args) =>
		spawnSync(bin, args, { cwd: project.path, env, encoding: 'utf8', timeout: 15_000 });
	const json = (...args) => {
		const run = osamu(...args, '--json');
		expect(run.status, run.stderr).toBe(0);
		return JSON.parse(run.stdout);
	};
	try {
		const name = `cli-${Date.now()}`;
		const board = await api('POST', '/boards', { name });
		await api('POST', `/boards/${board.id}/columns`, { name: 'Todo' });
		await api('POST', `/boards/${board.id}/columns`, { name: 'Done' });
		const { key } = await api('POST', '/api-keys', { name: 'cards', expires_in_days: 1 });
		expect(osamu('login', '--server', server, '--key', key).status).toBe(0);

		// O projeto vem do clone onde o comando roda.
		const created = json('card', 'create', 'Fix login', '--board', name, '-d', 'the form breaks');
		expect(created).toMatchObject({
			title: 'Fix login',
			description: 'the form breaks',
			board: { name },
			column: { name: 'Todo' },
			project: { name: project.name },
			position: 1,
			run: null
		});

		const moved = json('card', 'move', String(created.id), '--column', 'done');
		expect(moved.column.name).toBe('Done');
		expect(json('card', 'show', String(created.id)).column.name).toBe('Done');

		const list = json('card', 'list', '--board', name);
		expect(list.board.name).toBe(name);
		expect(list.cards).toEqual([
			expect.objectContaining({ id: created.id, column: 'Done', status: null, position: 1 })
		]);

		// A tela vê o mesmo card, na coluna para onde a CLI o levou.
		const view = await api('GET', `/boards/${board.id}`);
		expect(view.columns.find((c) => c.name === 'Done').cards.map((c) => c.id)).toEqual([
			created.id
		]);

		const missing = osamu('card', 'show', '999999');
		expect(missing.status).not.toBe(0);
		expect(missing.stderr).toContain('not found');
	} finally {
		rmSync(home, { recursive: true, force: true });
	}
});
