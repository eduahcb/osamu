import * as v from 'valibot';
import { http } from './http.ts';

const Used = v.object({ name: v.string(), version: v.number() });

export const RunSchema = v.object({
	id: v.number(),
	card_id: v.number(),
	kind: v.picklist(['agent', 'publish']),
	status: v.picklist(['queued', 'running', 'succeeded', 'failed', 'canceled']),
	error: v.string(),
	created_at: v.string(),
	started_at: v.nullable(v.string()),
	finished_at: v.nullable(v.string()),
	commit_hash: v.string(),
	tokens: v.number(),
	// Zero nas execuções antigas, que só guardaram o total.
	input_tokens: v.number(),
	output_tokens: v.number(),
	// O provedor que a execução usou; vazio até o runner pegar a execução e nas antigas.
	provider: v.optional(v.string(), ''),
	review: v.picklist(['', 'pending', 'approved', 'rejected']),
	// Vazio até o runner pegar a execução.
	context: v.object({
		agent: v.optional(Used),
		skills: v.optional(v.array(Used)),
		// O modelo que o runner de fato usou; ausente até ele pegar a execução e nas antigas.
		model: v.optional(v.string())
	})
});

export const RunEventSchema = v.object({
	id: v.number(),
	data: v.object({
		kind: v.string(),
		text: v.optional(v.string()),
		tool: v.optional(v.string()),
		input: v.optional(v.record(v.string(), v.unknown())),
		is_error: v.optional(v.boolean())
	})
});

const StateSchema = v.object({ runner_connected: v.boolean() });

export type Run = v.InferOutput<typeof RunSchema>;
export type RunEvent = v.InferOutput<typeof RunEventSchema>;

/** Da mais nova para a mais antiga. */
export const listRuns = (cardId: number) => http.get(`/cards/${cardId}/runs`, v.array(RunSchema));

export const cancelRun = (id: number) => http.post(`/runs/${id}/cancel`, {});
export const approveRun = (id: number) => http.post(`/runs/${id}/approve`, {});
export const requestChanges = (id: number, comment: string) =>
	http.post(`/runs/${id}/request-changes`, { comment });

/** Chama `onstate` a cada mudança de execução ou de runner. Devolve quem fecha. */
export function streamState(onstate: (state: v.InferOutput<typeof StateSchema>) => void) {
	const source = new EventSource(http.url('/stream'), { withCredentials: true });
	source.addEventListener('state', (message: MessageEvent<string>) => {
		onstate(v.parse(StateSchema, JSON.parse(message.data)));
	});
	return () => source.close();
}

/** Entrega o log desde o começo e segue ao vivo até a execução terminar. */
export function streamRun(id: number, onevent: (event: RunEvent) => void) {
	const source = new EventSource(http.url(`/runs/${id}/stream`), { withCredentials: true });
	source.addEventListener('log', (message: MessageEvent<string>) => {
		onevent(v.parse(RunEventSchema, JSON.parse(message.data)));
	});
	source.addEventListener('end', () => source.close());
	return () => source.close();
}
