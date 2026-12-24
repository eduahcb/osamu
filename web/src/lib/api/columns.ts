import * as v from 'valibot';
import { CardSchema } from './cards.ts';
import { http } from './http.ts';

export const ColumnSchema = v.object({
	id: v.number(),
	name: v.string(),
	agent_id: v.nullable(v.number()),
	produces: v.string(),
	advance: v.picklist(['manual', 'approval', 'auto']),
	/** Nome do provedor no runner; vazio: o runner decide (pelo modelo, ou o padrão). */
	provider: v.optional(v.string(), ''),
	/** Vazio usa o modelo padrão do provedor. */
	model: v.string(),
	cards: v.array(CardSchema)
});

export type Column = v.InferOutput<typeof ColumnSchema>;
export type ColumnConfig = Pick<Column, 'agent_id' | 'produces' | 'advance' | 'provider' | 'model'>;

export const createColumn = (boardId: number, name: string) =>
	http.post(`/boards/${boardId}/columns`, { name });

export const renameColumn = (id: number, name: string) => http.patch(`/columns/${id}`, { name });

export const configureColumn = (id: number, config: ColumnConfig) =>
	http.put(`/columns/${id}/agent`, config);

/** 0 é a primeira coluna. */
export const moveColumn = (id: number, position: number) =>
	http.post(`/columns/${id}/move`, { position });

export const deleteColumn = (id: number) => http.delete(`/columns/${id}`);
