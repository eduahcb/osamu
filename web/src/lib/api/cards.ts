import * as v from 'valibot';
import { http } from './http.ts';

export const CardSchema = v.object({
	id: v.number(),
	column_id: v.number(),
	project_id: v.number(),
	title: v.string(),
	description: v.string(),
	/** Vazio enquanto não houver PR. */
	pr_url: v.string()
});

export type Card = v.InferOutput<typeof CardSchema>;

export type CardChanges = Partial<Pick<Card, 'title' | 'description' | 'project_id'>>;

/** O que a modal de card novo devolve. */
export interface NewCard {
	columnId: number;
	title: string;
	description: string;
	projectId: number;
}

export const createCard = (
	columnId: number,
	title: string,
	projectId: number,
	description: string
) => http.post(`/columns/${columnId}/cards`, { title, project_id: projectId, description });

export const updateCard = (id: number, changes: CardChanges) => http.patch(`/cards/${id}`, changes);

export const moveCard = (id: number, columnId: number, position: number) =>
	http.post(`/cards/${id}/move`, { column_id: columnId, position });

/** Coloca na fila o envio da branch do card e a abertura do PR. */
export const publishCard = (id: number) => http.post(`/cards/${id}/publish`, {});

export const deleteCard = (id: number) => http.delete(`/cards/${id}`);
