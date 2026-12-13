import * as v from 'valibot';
import { CardSchema } from './cards.ts';
import { http } from './http.ts';

export const ColumnSchema = v.object({
	id: v.number(),
	name: v.string(),
	agent_id: v.nullable(v.number()),
	cards: v.array(CardSchema)
});

export type Column = v.InferOutput<typeof ColumnSchema>;

export const createColumn = (boardId: number, name: string) =>
	http.post(`/boards/${boardId}/columns`, { name });

export const renameColumn = (id: number, name: string) => http.patch(`/columns/${id}`, { name });

export const setColumnAgent = (id: number, agentId: number | null) =>
	http.put(`/columns/${id}/agent`, { agent_id: agentId });

export const deleteColumn = (id: number) => http.delete(`/columns/${id}`);
