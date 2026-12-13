import * as v from 'valibot';
import { http, type RequestOptions } from './http.ts';

export const ArtifactSchema = v.object({
	id: v.number(),
	/** Execução que escreveu; null quando foi você. */
	run_id: v.nullable(v.number()),
	name: v.string(),
	version: v.number(),
	content: v.string()
});

export type Artifact = v.InferOutput<typeof ArtifactSchema>;

/** A última versão de cada documento do card. */
export const listArtifacts = (cardId: number, options?: RequestOptions) =>
	http.get(`/cards/${cardId}/artifacts`, v.array(ArtifactSchema), options);

export const saveArtifact = (cardId: number, name: string, content: string) =>
	http.put(`/cards/${cardId}/artifacts/${encodeURIComponent(name)}`, { content });
