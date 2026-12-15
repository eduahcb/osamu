import { listAgents } from '#lib/api/agents.ts';
import { listBoards } from '#lib/api/boards.ts';
import { listProjects } from '#lib/api/projects.ts';
import { listSkills } from '#lib/api/skills.ts';
import { pageFrom } from '#lib/list-query.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, url }) => {
	const q = url.searchParams.get('q') ?? '';
	const page = pageFrom(url.searchParams.get('page'));
	const [boards, projects, skills, agents] = await Promise.all([
		listBoards({ q, page }, { fetch }),
		listProjects({ fetch }),
		listSkills({ fetch }),
		listAgents({ fetch })
	]);
	// Uma busca sem resultado não quer dizer que não há quadros.
	const hasBoards = boards.total > 0 || (q !== '' && (await listBoards({}, { fetch })).total > 0);
	return { q, boards, hasBoards, projects, skills, agents };
};
