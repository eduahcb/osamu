import * as v from 'valibot';
import { CardSchema } from './cards.ts';
import { http } from './http.ts';

export const ColumnSchema = v.object({
	id: v.number(),
	name: v.string(),
	instructions: v.string(),
	model: v.string(),
	tools: v.array(v.string()),
	cards: v.array(CardSchema)
});

export type Column = v.InferOutput<typeof ColumnSchema>;
export type ColumnAgent = Pick<Column, 'instructions' | 'model' | 'tools'>;

export const createColumn = (boardId: number, name: string) =>
	http.post(`/boards/${boardId}/columns`, { name });

export const renameColumn = (id: number, name: string) => http.patch(`/columns/${id}`, { name });

export const setColumnAgent = (id: number, agent: ColumnAgent) =>
	http.put(`/columns/${id}/agent`, agent);

export const deleteColumn = (id: number) => http.delete(`/columns/${id}`);
