import * as v from 'valibot';
import { listQuery } from '../list-query.ts';
import { pageSchema } from './page.ts';
import { http, type RequestOptions } from './http.ts';

export const AgentSchema = v.object({
	id: v.number(),
	version: v.number(),
	name: v.string(),
	description: v.string(),
	created_at: v.string(),
	instructions: v.string(),
	model: v.string(),
	tools: v.array(v.string()),
	skill_ids: v.array(v.number())
});

export type Agent = v.InferOutput<typeof AgentSchema>;
export type AgentInput = Omit<Agent, 'id' | 'version' | 'created_at'>;

export const AgentPageSchema = pageSchema(AgentSchema);

export const listAgents = (options?: RequestOptions) =>
	http.get('/agents', v.array(AgentSchema), options);

export const searchAgents = (
	{ q = '', page = 1 }: { q?: string; page?: number } = {},
	options?: RequestOptions
) => http.get(`/agents/search${listQuery(q, page)}`, AgentPageSchema, options);

/** Sem `id` cria; com `id` grava uma versão nova. */
export const saveAgent = (input: AgentInput, id?: number) =>
	id === undefined ? http.post('/agents', input) : http.put(`/agents/${id}`, input);

export const deleteAgent = (id: number) => http.delete(`/agents/${id}`);
