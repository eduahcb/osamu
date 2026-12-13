import { listBoards } from '#lib/api/boards.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch }) => ({ boards: await listBoards({ fetch }) });
