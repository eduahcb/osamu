import * as v from 'valibot';
import { CardSchema } from './cards.ts';
import { http } from './http.ts';

export const ColumnSchema = v.object({
	id: v.number(),
	name: v.string(),
	cards: v.array(CardSchema)
});

export type Column = v.InferOutput<typeof ColumnSchema>;

export const createColumn = (projectId: number, name: string) =>
	http.post(`/projects/${projectId}/columns`, { name });

export const renameColumn = (id: number, name: string) => http.patch(`/columns/${id}`, { name });

export const deleteColumn = (id: number) => http.delete(`/columns/${id}`);
