import { searchAgents } from '#lib/api/agents.ts';
import { listSkills } from '#lib/api/skills.ts';
import { pageFrom } from '#lib/list-query.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, depends, url }) => {
	depends('app:agents');
	const q = url.searchParams.get('q') ?? '';
	const page = pageFrom(url.searchParams.get('page'));
	const [agents, skills] = await Promise.all([
		searchAgents({ q, page }, { fetch }),
		listSkills({ fetch })
	]);
	// Uma busca sem resultado não quer dizer que não há agentes.
	const hasAgents = agents.total > 0 || (q !== '' && (await searchAgents({}, { fetch })).total > 0);
	return { q, agents, hasAgents, skills };
};
