import * as v from 'valibot';
import { boardQuery } from '../board-query.ts';
import { ColumnSchema } from './columns.ts';
import { http, type RequestOptions } from './http.ts';
import { RunSchema } from './runs.ts';

export const BoardSchema = v.object({
	id: v.number(),
	name: v.string(),
	created_at: v.string()
});

export const BoardPageSchema = v.object({
	items: v.array(BoardSchema),
	total: v.number(),
	page: v.number(),
	page_size: v.number()
});

export const BoardViewSchema = v.object({
	board: BoardSchema,
	columns: v.array(ColumnSchema),
	runs: v.array(RunSchema)
});

export type Board = v.InferOutput<typeof BoardSchema>;
export type BoardView = v.InferOutput<typeof BoardViewSchema>;

/** Os mais novos primeiro, uma página por vez. */
export const listBoards = ({ q = '', page = 1 } = {}, options?: RequestOptions) =>
	http.get(`/boards${boardQuery(q, page)}`, BoardPageSchema, options);

export const getBoard = (boardId: string, options?: RequestOptions) =>
	http.get(`/boards/${encodeURIComponent(boardId)}`, BoardViewSchema, options);

export const createBoard = async (name: string) =>
	v.parse(BoardSchema, await http.post('/boards', { name }));
