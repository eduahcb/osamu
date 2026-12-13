import * as v from 'valibot';
import { listQuery } from '../list-query.ts';
import { http, type RequestOptions } from './http.ts';

export const RepositorySchema = v.object({
	id: v.number(),
	name: v.string(),
	path: v.string(),
	created_at: v.string()
});

export const RepositoryPageSchema = v.object({
	items: v.array(RepositorySchema),
	total: v.number(),
	page: v.number(),
	page_size: v.number()
});

export const RepositoryInputSchema = v.object({
	name: v.pipe(v.string(), v.trim(), v.nonEmpty('Name is required')),
	path: v.pipe(v.string(), v.trim(), v.startsWith('/', 'Use an absolute path'))
});

export type Repository = v.InferOutput<typeof RepositorySchema>;
export type RepositoryInput = v.InferOutput<typeof RepositoryInputSchema>;

export const listRepositories = (options?: RequestOptions) =>
	http.get('/repositories', v.array(RepositorySchema), options);

export const searchRepositories = (
	{ q = '', page = 1 }: { q?: string; page?: number } = {},
	options?: RequestOptions
) => http.get(`/repositories/search${listQuery(q, page)}`, RepositoryPageSchema, options);

export const createRepository = (input: RepositoryInput) => http.post('/repositories', input);

export const deleteRepository = (id: number) => http.delete(`/repositories/${id}`);
