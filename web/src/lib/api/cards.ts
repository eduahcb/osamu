import * as v from 'valibot';
import { http } from './http.ts';

export const CardSchema = v.object({
	id: v.number(),
	column_id: v.number(),
	title: v.string(),
	description: v.string()
});

export type Card = v.InferOutput<typeof CardSchema>;

export const createCard = (columnId: number, title: string) =>
	http.post(`/columns/${columnId}/cards`, { title });

export const updateCard = (id: number, changes: { title?: string; description?: string }) =>
	http.patch(`/cards/${id}`, changes);

export const moveCard = (id: number, columnId: number, position: number) =>
	http.post(`/cards/${id}/move`, { column_id: columnId, position });

export const deleteCard = (id: number) => http.delete(`/cards/${id}`);
