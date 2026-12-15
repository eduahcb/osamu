import * as v from 'valibot';
import { listQuery } from '../list-query.ts';
import { pageSchema } from './page.ts';
import { http, type RequestOptions } from './http.ts';

export const ProjectSchema = v.object({
	id: v.number(),
	name: v.string(),
	origin: v.string(),
	created_at: v.string()
});

export const ProjectPageSchema = pageSchema(ProjectSchema);

export const ProjectInputSchema = v.object({
	origin: v.pipe(v.string(), v.trim(), v.nonEmpty('Repository URL is required'))
});

export type Project = v.InferOutput<typeof ProjectSchema>;
export type ProjectInput = v.InferOutput<typeof ProjectInputSchema>;

export const listProjects = (options?: RequestOptions) =>
	http.get('/projects', v.array(ProjectSchema), options);

export const searchProjects = (
	{ q = '', page = 1 }: { q?: string; page?: number } = {},
	options?: RequestOptions
) => http.get(`/projects/search${listQuery(q, page)}`, ProjectPageSchema, options);

export const createProject = (input: ProjectInput) => http.post('/projects', input);

export const deleteProject = (id: number) => http.delete(`/projects/${id}`);
