import { listSkills } from '#lib/api/skills.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch }) => ({ skills: await listSkills({ fetch }) });
