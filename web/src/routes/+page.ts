import { listProjects } from '#lib/api/projects.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, depends }) => {
	depends('app:projects');
	return { projects: await listProjects({ fetch }) };
};
