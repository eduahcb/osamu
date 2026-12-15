import { listApiKeys } from '#lib/api/api-keys.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, depends }) => {
	depends('app:api-keys');
	return { keys: await listApiKeys({ fetch }) };
};
