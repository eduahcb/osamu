import { listAgents } from '#lib/api/agents.ts';
import { listSkills } from '#lib/api/skills.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, depends }) => {
	depends('app:agents');
	const [agents, skills] = await Promise.all([listAgents({ fetch }), listSkills({ fetch })]);
	return { agents, skills };
};
