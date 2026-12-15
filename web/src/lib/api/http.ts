// Transporte: tudo o que é comum a qualquer chamada ao server.
import { API_URL } from '$app/env/public';
import * as v from 'valibot';

export interface RequestOptions {
	/** Dentro de um load(), passe o fetch do SvelteKit. */
	fetch?: typeof globalThis.fetch;
}

export class ApiError extends Error {
	constructor(
		readonly status: number,
		message: string
	) {
		super(message);
	}
}

let unauthorized: (() => void) | undefined;

/** Avisa quando o server responde 401 (a sessão acabou) em qualquer chamada, menos a /me. */
export function onUnauthorized(handler: (() => void) | undefined) {
	unauthorized = handler;
}

async function send(method: string, path: string, body?: unknown, options: RequestOptions = {}) {
	const fetch = options.fetch ?? globalThis.fetch.bind(globalThis);
	const response = await fetch(`${API_URL}/api${path}`, {
		method,
		// A sessão é um cookie, e o server fica em outra origem.
		credentials: 'include',
		// O server só aceita escrita com este Content-Type.
		headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
		body: body === undefined ? undefined : JSON.stringify(body)
	});
	if (response.status === 401 && path !== '/me') unauthorized?.();
	if (!response.ok) {
		const data = (await response.json().catch(() => null)) as { error?: string } | null;
		throw new ApiError(response.status, data?.error ?? `Request failed (${response.status})`);
	}
	return response.status === 204 ? null : ((await response.json()) as unknown);
}

export const http = {
	/** Endereço completo, para o que não passa pelo fetch (EventSource). */
	url: (path: string) => `${API_URL}/api${path}`,
	/** Toda leitura é conferida contra um schema. */
	async get<S extends v.GenericSchema>(path: string, schema: S, options?: RequestOptions) {
		return v.parse(schema, await send('GET', path, undefined, options));
	},
	post: (path: string, body: unknown) => send('POST', path, body),
	put: (path: string, body: unknown) => send('PUT', path, body),
	patch: (path: string, body: unknown) => send('PATCH', path, body),
	delete: (path: string) => send('DELETE', path)
};
