import * as v from 'valibot';
import { http, type RequestOptions } from './http.ts';

/** Os modelos que o runner anunciou por último, mesmo que ele esteja desligado agora. */
export const RunnerModelsSchema = v.object({
	connected: v.boolean(),
	executor: v.string(),
	models: v.array(v.string()),
	/** Por que o runner não conseguiu listar (chave errada, provedor fora do ar); vazio se conseguiu. */
	error: v.string(),
	/** Nulo: o runner nunca anunciou. */
	updated_at: v.nullable(v.string())
});

export type RunnerModels = v.InferOutput<typeof RunnerModelsSchema>;

export const getRunnerModels = (options?: RequestOptions) =>
	http.get('/runner/models', RunnerModelsSchema, options);

/** Pede ao runner conectado que busque os modelos de novo. A lista nova chega pelo stream de estado. */
export const refreshRunnerModels = () => http.post('/runner/models/refresh', {});
