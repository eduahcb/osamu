import { listSkills } from '#lib/api/skills.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, depends }) => {
	depends('app:skills');
	return { skills: await listSkills({ fetch }) };
};
