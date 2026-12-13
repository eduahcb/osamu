import * as v from 'valibot';
import { http, type RequestOptions } from './http.ts';

export const ReferenceSchema = v.object({ name: v.string(), content: v.string() });

export const SkillSchema = v.object({
	id: v.number(),
	version: v.number(),
	name: v.string(),
	description: v.string(),
	body: v.string(),
	references: v.array(ReferenceSchema)
});

export type Reference = v.InferOutput<typeof ReferenceSchema>;
export type Skill = v.InferOutput<typeof SkillSchema>;
export type SkillInput = Omit<Skill, 'id' | 'version'>;

export const listSkills = (options?: RequestOptions) =>
	http.get('/skills', v.array(SkillSchema), options);

/** Sem `id` cria; com `id` grava uma versão nova. */
export const saveSkill = (input: SkillInput, id?: number) =>
	id === undefined ? http.post('/skills', input) : http.put(`/skills/${id}`, input);

export const deleteSkill = (id: number) => http.delete(`/skills/${id}`);
