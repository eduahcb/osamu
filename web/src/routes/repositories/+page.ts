import { listRepositories } from '#lib/api/repositories.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, depends }) => {
	depends('app:repositories');
	return { repositories: await listRepositories({ fetch }) };
};
