import { expect, test as base } from '@playwright/test';
import { execFileSync, spawn } from 'node:child_process';
import { mkdtempSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

const e2e = fileURLToPath(new URL('..', import.meta.url));

export async function api(method, path, body) {
	const response = await fetch(`http://127.0.0.1:8081/api${path}`, {
		method,
		headers: { 'Content-Type': 'application/json' },
		body: body && JSON.stringify(body)
	});
	if (!response.ok) throw new Error(`${method} ${path}: ${response.status}`);
	return response.status === 204 ? null : response.json();
}

export const test = base.extend({
	// Qualquer erro no console do navegador reprova o teste, salvo os anunciados.
	problems: [
		async ({ page }, use) => {
			const problems = [];
			page.on('console', (m) => ['error', 'warning'].includes(m.type()) && problems.push(`${m.text()} ${m.location().url}`));
			page.on('pageerror', (e) => problems.push(e.message));
			await use(problems);
			expect(problems).toEqual([]);
		},
		{ auto: true }
	],
	// Um repositório git de verdade, cadastrado no Osamu.
	repository: async ({}, use) => {
		const path = mkdtempSync(join(tmpdir(), 'osamu-e2e-'));
		const git = (...args) => execFileSync('git', ['-C', path, ...args]);
		git('init', '-q');
		git('config', 'user.name', 'e2e');
		git('config', 'user.email', 'e2e@example.com');
		git('commit', '-q', '--allow-empty', '-m', 'inicial');
		const name = path.split('-').at(-1);
		await use(await api('POST', '/repositories', { name, path }));
		rmSync(path, { recursive: true, force: true });
	},
	// Liga o runner quando o teste pedir, e o desliga no fim.
	startRunner: async ({}, use) => {
		const home = mkdtempSync(join(tmpdir(), 'osamu-home-'));
		let runner;
		await use(() => {
			runner = spawn(`${e2e}.bin/runner`, ['--connect'], {
				cwd: `${e2e}.tmp`,
				stdio: 'ignore',
				env: {
					PATH: process.env.PATH,
					HOME: home,
					OSAMU_HOME: home,
					OSAMU_BASE_URL: 'http://127.0.0.1:5198',
					OSAMU_MODEL: 'falso',
					OSAMU_SERVER_URL: 'ws://127.0.0.1:8081/api/runner/ws'
				}
			});
		});
		if (runner) {
			const exited = new Promise((resolve) => runner.once('exit', resolve));
			runner.kill('SIGINT');
			await exited;
		}
		rmSync(home, { recursive: true, force: true });
	}
});

export { expect };
