import { API_URL } from '$app/env/public';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { moveCard } from './cards.ts';
import { deleteColumn } from './columns.ts';
import { ApiError } from './http.ts';
import { listProjects } from './projects.ts';

const respond = (status: number, body: unknown) =>
	vi.fn<typeof fetch>().mockResolvedValue(new Response(JSON.stringify(body), { status }));

afterEach(() => vi.unstubAllGlobals());

describe('api', () => {
	it('sends JSON with the content type the server requires', async () => {
		const fetch = respond(200, {});
		vi.stubGlobal('fetch', fetch);
		await moveCard(7, 2, 0);

		expect(fetch).toHaveBeenCalledWith(`${API_URL}/api/cards/7/move`, {
			method: 'POST',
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
		await expect(listProjects({ fetch })).rejects.toThrow();
		expect(fetch).toHaveBeenCalledOnce();
	});
});
