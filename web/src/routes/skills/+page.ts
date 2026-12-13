import { searchSkills } from '#lib/api/skills.ts';
import { pageFrom } from '#lib/list-query.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, depends, url }) => {
	depends('app:skills');
	const q = url.searchParams.get('q') ?? '';
	const page = pageFrom(url.searchParams.get('page'));
	const skills = await searchSkills({ q, page }, { fetch });
	// Uma busca sem resultado não quer dizer que não há skills.
	const hasSkills = skills.total > 0 || (q !== '' && (await searchSkills({}, { fetch })).total > 0);
	return { q, skills, hasSkills };
};
