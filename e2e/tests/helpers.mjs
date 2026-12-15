import { expect, test as base } from '@playwright/test';
import { execFileSync } from 'node:child_process';
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { cookieFile } from '../login.mjs';

const e2e = fileURLToPath(new URL('..', import.meta.url));

export async function api(method, path, body) {
	const response = await fetch(`http://127.0.0.1:8081/api${path}`, {
		method,
		// Entra como a mesma pessoa dos testes de navegador (ver login.mjs).
		headers: { 'Content-Type': 'application/json', Cookie: readFileSync(cookieFile, 'utf8') },
		body: body && JSON.stringify(body)
	});
	if (!response.ok) throw new Error(`${method} ${path}: ${response.status}`);
	return response.status === 204 ? null : response.json();
}

// Resposta simulada de API: com cookie, o CORS não aceita "*", só a origem exata.
export const mockHeaders = {
	'Access-Control-Allow-Origin': 'http://127.0.0.1:5199',
	'Access-Control-Allow-Credentials': 'true'
};

export const test = base.extend({
	// Qualquer erro no console do navegador reprova o teste, salvo os anunciados.
	problems: [
		async ({ page }, use) => {
			const problems = [];
			page.on(
				'console',
				(m) =>
					['error', 'warning'].includes(m.type()) &&
					problems.push(`${m.text()} ${m.location().url}`)
			);
			page.on('pageerror', (e) => problems.push(e.message));
			await use(problems);
			expect(problems).toEqual([]);
		},
		{ auto: true }
	],
	// Um repositório git de verdade, cadastrado no Osamu.
	project: async ({}, use) => {
		const path = mkdtempSync(join(tmpdir(), 'osamu-e2e-'));
		const git = (...args) => execFileSync('git', ['-C', path, ...args]);
		git('init', '-q');
		git('config', 'user.name', 'e2e');
		git('config', 'user.email', 'e2e@example.com');
		git('commit', '-q', '--allow-empty', '-m', 'inicial');
		// O "GitHub" do teste é um repositório local.
		const origin = mkdtempSync(join(tmpdir(), 'osamu-origin-'));
		execFileSync('git', ['-C', origin, 'init', '-q', '--bare']);
		git('remote', 'add', 'origin', origin);
		git('push', '-q', 'origin', 'HEAD:main');
		// O server conhece só o origin; a pasta do clone é do runner (projects.json).
		await use({ ...(await api('POST', '/projects', { origin })), origin, path });
		rmSync(origin, { recursive: true, force: true });
		rmSync(path, { recursive: true, force: true });
	},
	// Liga o runner quando o teste pedir, e o desliga no fim.
	startRunner: async ({ project }, use) => {
		const home = mkdtempSync(join(tmpdir(), 'osamu-home-'));
		let runnerEnv;
		// Um "gh" de mentira: nenhum teste fala com o GitHub.
		writeFileSync(
			join(home, 'gh'),
			'#!/bin/sh\n[ "$2" = create ] && echo https://github.example/pull/1\nexit 0\n',
			{ mode: 0o700 }
		);
		await use(async () => {
			// Como uma pessoa faria: cria uma chave, entra com a CLI e registra o clone.
			const { key } = await api('POST', '/api-keys', { name: 'runner', expires_in_days: null });
			const env = { PATH: `${home}:${process.env.PATH}`, HOME: home, OSAMU_HOME: home };
			const osamu = (...args) =>
				execFileSync(`${e2e}.bin/osamu`, args, { cwd: project.path, env, stdio: 'pipe' });
			osamu('login', '--server', 'http://127.0.0.1:8081', '--key', key);
			osamu('project', 'add');
			// Em segundo plano, como uma pessoa o liga: o comando só volta quando ele conectou.
			runnerEnv = { ...env, OSAMU_BASE_URL: 'http://127.0.0.1:5198', OSAMU_MODEL: 'falso' };
			const started = execFileSync(`${e2e}.bin/osamu`, ['runner'], {
				cwd: `${e2e}.tmp`,
				env: runnerEnv,
				encoding: 'utf8'
			});
			expect(started).toContain('runner is connected to http://127.0.0.1:8081');
		});
		if (runnerEnv) {
			const stopped = execFileSync(`${e2e}.bin/osamu`, ['runner', 'stop'], {
				env: runnerEnv,
				encoding: 'utf8'
			});
			expect(stopped).toContain('runner stopped');
		}
		rmSync(home, { recursive: true, force: true });
	}
});

export { expect };
