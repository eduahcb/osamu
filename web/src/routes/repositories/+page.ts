import { searchRepositories } from '#lib/api/repositories.ts';
import { pageFrom } from '#lib/list-query.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ fetch, depends, url }) => {
	depends('app:repositories');
	const q = url.searchParams.get('q') ?? '';
	const page = pageFrom(url.searchParams.get('page'));
	const repositories = await searchRepositories({ q, page }, { fetch });
	// Uma busca sem resultado não quer dizer que não há repositórios.
	const hasRepositories =
		repositories.total > 0 || (q !== '' && (await searchRepositories({}, { fetch })).total > 0);
	return { q, repositories, hasRepositories };
};
