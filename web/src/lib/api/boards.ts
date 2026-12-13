import * as v from 'valibot';
import { ColumnSchema } from './columns.ts';
import { http, type RequestOptions } from './http.ts';
import { RunSchema } from './runs.ts';

export const BoardSchema = v.object({
	id: v.number(),
	name: v.string()
});

export const BoardViewSchema = v.object({
	board: BoardSchema,
	columns: v.array(ColumnSchema),
	runs: v.array(RunSchema)
});

export type Board = v.InferOutput<typeof BoardSchema>;
export type BoardView = v.InferOutput<typeof BoardViewSchema>;

export const listBoards = (options?: RequestOptions) =>
	http.get('/boards', v.array(BoardSchema), options);

export const getBoard = (boardId: string, options?: RequestOptions) =>
	http.get(`/boards/${encodeURIComponent(boardId)}`, BoardViewSchema, options);

export const createBoard = async (name: string) =>
	v.parse(BoardSchema, await http.post('/boards', { name }));
