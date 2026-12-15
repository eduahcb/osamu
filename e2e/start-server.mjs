// Recria o banco de teste, compila o server e o osamu (CLI e runner) e sobe o server.
import { execFileSync, spawn } from 'node:child_process';
import { mkdirSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import pg from 'pg';

const here = fileURLToPath(new URL('.', import.meta.url));
const root = fileURLToPath(new URL('..', import.meta.url));
const base =
	process.env.OSAMU_TEST_DATABASE_URL ??
	'postgres://osamu:osamu@127.0.0.1:5432/osamu?sslmode=disable';

const admin = new pg.Client({ connectionString: base });
await admin.connect();
await admin.query('DROP DATABASE IF EXISTS osamu_e2e WITH (FORCE)');
await admin.query('CREATE DATABASE osamu_e2e');
await admin.end();

for (const name of ['server', 'osamu']) {
	execFileSync('go', ['build', '-o', `${here}.bin/${name}`, `./cmd/${name}`], {
		cwd: root,
		stdio: 'inherit'
	});
}

const url = new URL(base);
url.pathname = '/osamu_e2e';
// A pasta de trabalho é vazia de propósito: assim o seu .env não é carregado.
mkdirSync(`${here}.tmp`, { recursive: true });
const server = spawn(`${here}.bin/server`, {
	cwd: `${here}.tmp`,
	stdio: 'inherit',
	env: {
		PATH: process.env.PATH,
		OSAMU_ADDR: '127.0.0.1:8081',
		OSAMU_DATABASE_URL: url.href,
		OSAMU_ALLOWED_ORIGINS: 'http://127.0.0.1:5199',
		// O login é o de verdade; só o "Google" é de mentira (fake-oidc.mjs).
		OSAMU_PUBLIC_URL: 'http://127.0.0.1:8081',
		OSAMU_WEB_URL: 'http://127.0.0.1:5199',
		OSAMU_OIDC_ISSUER: 'http://127.0.0.1:5197',
		OSAMU_GOOGLE_CLIENT_ID: 'e2e-client',
		OSAMU_GOOGLE_CLIENT_SECRET: 'e2e-secret'
	}
});
for (const signal of ['SIGINT', 'SIGTERM']) process.on(signal, () => server.kill(signal));
server.on('exit', (code) => process.exit(code ?? 0));
