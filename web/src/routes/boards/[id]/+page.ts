import { error } from '@sveltejs/kit';
import { listAgents } from '#lib/api/agents.ts';
import { getBoard } from '#lib/api/boards.ts';
import { ApiError } from '#lib/api/http.ts';
import { listProjects } from '#lib/api/projects.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, params, depends }) => {
	// invalidate('app:board') recarrega o quadro depois de cada mudança.
	depends('app:board');
	try {
		const [view, projects, agents] = await Promise.all([
			getBoard(params.id, { fetch }),
			listProjects({ fetch }),
			listAgents({ fetch })
		]);
		return { view, projects, agents };
	} catch (cause) {
		if (cause instanceof ApiError) error(cause.status, cause.message);
		throw cause;
	}
};
