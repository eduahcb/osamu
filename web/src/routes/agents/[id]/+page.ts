import { error } from '@sveltejs/kit';
import { listAgents } from '#lib/api/agents.ts';
import { listSkills } from '#lib/api/skills.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, params }) => {
	const [agents, skills] = await Promise.all([listAgents({ fetch }), listSkills({ fetch })]);
	const agent = agents.find((a) => String(a.id) === params.id);
	if (!agent) error(404, 'Agent not found');
	return { agent, skills };
};
