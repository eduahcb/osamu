import { searchProjects } from '#lib/api/projects.ts';
import { pageFrom } from '#lib/list-query.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, depends, url }) => {
	depends('app:projects');
	const q = url.searchParams.get('q') ?? '';
	const page = pageFrom(url.searchParams.get('page'));
	const projects = await searchProjects({ q, page }, { fetch });
	// Uma busca sem resultado não quer dizer que não há projetos.
	const hasProjects =
		projects.total > 0 || (q !== '' && (await searchProjects({}, { fetch })).total > 0);
	return { q, projects, hasProjects };
};
