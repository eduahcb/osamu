import { listAgents } from '#lib/api/agents.ts';
import { listBoards } from '#lib/api/boards.ts';
import { listRepositories } from '#lib/api/repositories.ts';
import { listSkills } from '#lib/api/skills.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch }) => {
	const [boards, repositories, skills, agents] = await Promise.all([
		listBoards({ fetch }),
		listRepositories({ fetch }),
		listSkills({ fetch }),
		listAgents({ fetch })
	]);
	return { boards, repositories, skills, agents };
};
