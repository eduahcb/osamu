import { error } from '@sveltejs/kit';
import { listSkills } from '#lib/api/skills.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, params }) => {
	const skill = (await listSkills({ fetch })).find((s) => String(s.id) === params.id);
	if (!skill) error(404, 'Skill not found');
	return { skill };
};
