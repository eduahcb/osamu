import { error } from '@sveltejs/kit';
import { ApiError } from '#lib/api/http.ts';
import { getBoard } from '#lib/api/projects.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, params, depends }) => {
	// invalidate('app:board') recarrega o quadro depois de cada mudança.
	depends('app:board');
	try {
		return { board: await getBoard(params.id, { fetch }) };
	} catch (cause) {
		if (cause instanceof ApiError) error(cause.status, cause.message);
		throw cause;
	}
};
