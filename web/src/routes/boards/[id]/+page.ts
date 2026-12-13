import { error } from '@sveltejs/kit';
import { getBoard } from '#lib/api/boards.ts';
import { ApiError } from '#lib/api/http.ts';
import { listRepositories } from '#lib/api/repositories.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, params, depends }) => {
	// invalidate('app:board') recarrega o quadro depois de cada mudança.
	depends('app:board');
	try {
		const [view, repositories] = await Promise.all([
			getBoard(params.id, { fetch }),
			listRepositories({ fetch })
		]);
		return { view, repositories };
	} catch (cause) {
		if (cause instanceof ApiError) error(cause.status, cause.message);
		throw cause;
	}
};
