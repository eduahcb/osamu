import { listAgents } from '#lib/api/agents.ts';
import { listBoards } from '#lib/api/boards.ts';
import { listRepositories } from '#lib/api/repositories.ts';
import { listSkills } from '#lib/api/skills.ts';
import { pageFrom } from '#lib/board-query.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, url }) => {
	const q = url.searchParams.get('q') ?? '';
	const page = pageFrom(url.searchParams.get('page'));
	const [boards, repositories, skills, agents] = await Promise.all([
		listBoards({ q, page }, { fetch }),
		listRepositories({ fetch }),
		listSkills({ fetch }),
		listAgents({ fetch })
	]);
	// Uma busca sem resultado não quer dizer que não há quadros.
	const hasBoards = boards.total > 0 || (q !== '' && (await listBoards({}, { fetch })).total > 0);
	return { q, boards, hasBoards, repositories, skills, agents };
};
