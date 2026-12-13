import * as v from 'valibot';
import { ColumnSchema } from './columns.ts';
import { http, type RequestOptions } from './http.ts';

export const ProjectSchema = v.object({
	id: v.number(),
	name: v.string(),
	repo_path: v.string()
});

export const ProjectInputSchema = v.object({
	name: v.pipe(v.string(), v.trim(), v.nonEmpty('Name is required')),
	repo_path: v.pipe(v.string(), v.trim(), v.startsWith('/', 'Use an absolute path'))
});

export const BoardSchema = v.object({
	project: ProjectSchema,
	columns: v.array(ColumnSchema)
});

export type Project = v.InferOutput<typeof ProjectSchema>;
export type ProjectInput = v.InferOutput<typeof ProjectInputSchema>;
export type Board = v.InferOutput<typeof BoardSchema>;

export const listProjects = (options?: RequestOptions) =>
	http.get('/projects', v.array(ProjectSchema), options);

export const getBoard = (projectId: string, options?: RequestOptions) =>
	http.get(`/projects/${encodeURIComponent(projectId)}/board`, BoardSchema, options);

export const createProject = async (input: ProjectInput) =>
	v.parse(ProjectSchema, await http.post('/projects', input));
