// Um "Google" previsível, no formato do OpenID Connect. Nenhum teste fala com o Google.
// Aprova na hora, sempre como a mesma pessoa, como quem já estivesse logado lá.
import { createHash, generateKeyPairSync, sign } from 'node:crypto';
import { createServer } from 'node:http';

const port = 5197;
const issuer = `http://127.0.0.1:${port}`;
export const clientId = 'e2e-client';
export const clientSecret = 'e2e-secret';
// A foto também vem do "Google": um PNG de um pixel.
const photo = Buffer.from(
	'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==',
	'base64'
);
const person = {
	sub: 'e2e-1',
	email: 'e2e@example.com',
	name: 'Pessoa E2E',
	picture: `${issuer}/avatar.png`
};

const { privateKey, publicKey } = generateKeyPairSync('rsa', { modulusLength: 2048 });
const jwk = { ...publicKey.export({ format: 'jwk' }), kid: 'k1', alg: 'RS256', use: 'sig' };
const grants = new Map();

const b64 = (value) => Buffer.from(typeof value === 'string' ? value : JSON.stringify(value)).toString('base64url');

function idToken(nonce) {
	const now = Math.floor(Date.now() / 1000);
	const head = b64({ alg: 'RS256', typ: 'JWT', kid: 'k1' });
	const body = b64({
		iss: issuer, aud: clientId, iat: now, exp: now + 3600, nonce,
		sub: person.sub, email: person.email, email_verified: true, name: person.name, picture: person.picture
	});
	return `${head}.${body}.${sign('RSA-SHA256', Buffer.from(`${head}.${body}`), privateKey).toString('base64url')}`;
}

function json(response, status, body) {
	response.writeHead(status, { 'Content-Type': 'application/json' });
	response.end(JSON.stringify(body));
}

createServer((request, response) => {
	const url = new URL(request.url, issuer);
	if (url.pathname === '/health') return response.end('ok');
	if (url.pathname === '/.well-known/openid-configuration') {
		return json(response, 200, {
			issuer,
			authorization_endpoint: `${issuer}/authorize`,
			token_endpoint: `${issuer}/token`,
			jwks_uri: `${issuer}/keys`,
			id_token_signing_alg_values_supported: ['RS256']
		});
	}
	if (url.pathname === '/avatar.png') {
		response.writeHead(200, { 'Content-Type': 'image/png' });
		return response.end(photo);
	}
	if (url.pathname === '/keys') return json(response, 200, { keys: [jwk] });

	if (url.pathname === '/authorize') {
		const q = url.searchParams;
		if (q.get('client_id') !== clientId || q.get('code_challenge_method') !== 'S256') {
			return json(response, 400, { error: 'invalid_request' });
		}
		const code = Math.random().toString(36).slice(2);
		grants.set(code, { nonce: q.get('nonce'), challenge: q.get('code_challenge') });
		const back = new URL(q.get('redirect_uri'));
		back.searchParams.set('code', code);
		back.searchParams.set('state', q.get('state'));
		response.writeHead(302, { Location: back.href });
		return response.end();
	}

	if (url.pathname === '/token' && request.method === 'POST') {
		let raw = '';
		request.on('data', (chunk) => (raw += chunk));
		return request.on('end', () => {
			const form = new URLSearchParams(raw);
			const basic = Buffer.from((request.headers.authorization ?? '').replace(/^Basic /, ''), 'base64').toString();
			const [id, secret] = basic ? basic.split(':').map(decodeURIComponent) : [form.get('client_id'), form.get('client_secret')];
			const grant = grants.get(form.get('code'));
			grants.delete(form.get('code'));
			const verifier = createHash('sha256').update(form.get('code_verifier') ?? '').digest('base64url');
			if (id !== clientId || secret !== clientSecret || !grant || verifier !== grant.challenge) {
				return json(response, 400, { error: 'invalid_grant' });
			}
			json(response, 200, { access_token: 'x', token_type: 'Bearer', expires_in: 3600, id_token: idToken(grant.nonce) });
		});
	}
	response.writeHead(404).end();
}).listen(port, '127.0.0.1');
