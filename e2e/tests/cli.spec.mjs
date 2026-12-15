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
