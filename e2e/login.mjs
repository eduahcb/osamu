// Entra no Osamu como o navegador entraria, mas por fora dele, uma vez para todos os testes.
import { mkdirSync, writeFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

const here = fileURLToPath(new URL('.', import.meta.url));
export const stateFile = `${here}.tmp/state.json`;
export const cookieFile = `${here}.tmp/cookie.txt`;
const api = 'http://127.0.0.1:8081';

const cookieOf = (response, name) => {
	const line = response.headers.getSetCookie().find((c) => c.startsWith(`${name}=`));
	if (!line) throw new Error(`login: no ${name} cookie (${response.status})`);
	return line.split(';')[0];
};
const get = (url, cookie) =>
	fetch(url, { redirect: 'manual', headers: cookie ? { Cookie: cookie } : {} });

export default async function login() {
	// Osamu -> "Google" -> Osamu, seguindo cada redirecionamento à mão.
	const start = await get(`${api}/api/auth/google`);
	const flow = cookieOf(start, 'osamu_oauth');
	const approved = await get(start.headers.get('location'));
	const done = await get(approved.headers.get('location'), flow);
	const session = cookieOf(done, 'osamu_session');

	mkdirSync(`${here}.tmp`, { recursive: true });
	const [name, value] = session.split('=');
	// O estado do navegador, para o Playwright; e o cookie puro, para as chamadas diretas à API.
	writeFileSync(
		stateFile,
		JSON.stringify({
			cookies: [
				{ name, value, domain: '127.0.0.1', path: '/', expires: -1, httpOnly: true, secure: false, sameSite: 'Lax' }
			],
			origins: []
		})
	);
	writeFileSync(cookieFile, session);
}
