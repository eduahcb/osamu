import { API_URL } from '$app/env/public';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { moveCard } from './cards.ts';
import { deleteColumn } from './columns.ts';
import { getMe, loginUrl, logout } from './auth.ts';
import { ApiError, onUnauthorized } from './http.ts';
import { listBoards } from './boards.ts';

const respond = (status: number, body: unknown) =>
	vi.fn<typeof fetch>().mockResolvedValue(new Response(JSON.stringify(body), { status }));

afterEach(() => {
	vi.unstubAllGlobals();
	onUnauthorized(undefined);
});

describe('api', () => {
	it('sends JSON with the content type the server requires', async () => {
		const fetch = respond(200, {});
		vi.stubGlobal('fetch', fetch);
		await moveCard(7, 2, 0);

		expect(fetch).toHaveBeenCalledWith(`${API_URL}/api/cards/7/move`, {
			method: 'POST',
			credentials: 'include',
			headers: { 'Content-Type': 'application/json' },
			body: '{"column_id":2,"position":0}'
		});
	});

	it('turns an error response into ApiError', async () => {
		vi.stubGlobal('fetch', respond(409, { error: 'conflict' }));
		await expect(deleteColumn(1)).rejects.toEqual(new ApiError(409, 'conflict'));
	});

	it('uses the given fetch and rejects an unexpected shape', async () => {
		const fetch = respond(200, [{ id: 'um' }]);
		await expect(listBoards({}, { fetch })).rejects.toThrow();
		expect(fetch).toHaveBeenCalledOnce();
	});

	it('warns when the session ends, except when asking who is logged in', async () => {
		const warn = vi.fn();
		onUnauthorized(warn);

		vi.stubGlobal('fetch', respond(401, { error: 'unauthenticated' }));
		await expect(deleteColumn(1)).rejects.toEqual(new ApiError(401, 'unauthenticated'));
		expect(warn).toHaveBeenCalledOnce();

		expect(await getMe()).toBeNull();
		expect(warn).toHaveBeenCalledOnce();
	});
});

describe('auth', () => {
	const ana = { id: 1, name: 'Ana', email: 'ana@example.com', image: '' };

	it('reads who is logged in', async () => {
		vi.stubGlobal('fetch', respond(200, ana));
		expect(await getMe()).toEqual(ana);
	});

	it('does not hide other errors as "logged out"', async () => {
		vi.stubGlobal('fetch', respond(500, { error: 'internal error' }));
		await expect(getMe()).rejects.toEqual(new ApiError(500, 'internal error'));
	});

	it('logs out with a POST and builds the login address', async () => {
		const fetch = vi
			.fn<typeof globalThis.fetch>()
			.mockResolvedValue(new Response(null, { status: 204 }));
		vi.stubGlobal('fetch', fetch);
		await logout();
		expect(fetch).toHaveBeenCalledWith(
			`${API_URL}/api/auth/logout`,
			expect.objectContaining({ method: 'POST', credentials: 'include' })
		);
		expect(loginUrl()).toBe(`${API_URL}/api/auth/google`);
	});
});
