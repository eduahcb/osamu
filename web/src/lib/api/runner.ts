import * as v from 'valibot';
import { http, type RequestOptions } from './http.ts';

/** Um provedor do runner e os modelos que ele listou. */
export const ProviderModelsSchema = v.object({
	name: v.string(),
	/** `claude-code`, `openai-compatible`… */
	type: v.string(),
	models: v.array(v.string()),
	/** Por que este provedor não conseguiu listar; vazio se conseguiu. */
	error: v.string()
});

export type ProviderModels = v.InferOutput<typeof ProviderModelsSchema>;

/**
 * Os modelos que o runner anunciou por último, mesmo que ele esteja desligado agora.
 * `executor`, `models` e `error` são os do provedor padrão.
 */
export const RunnerModelsSchema = v.object({
	connected: v.boolean(),
	executor: v.string(),
	models: v.array(v.string()),
	/** Por que o runner não conseguiu listar (chave errada, provedor fora do ar); vazio se conseguiu. */
	error: v.string(),
	/** Nulo: o runner nunca anunciou. */
	updated_at: v.nullable(v.string()),
	// Um server mais antigo não manda os provedores: a tela cai nos campos do padrão.
	providers: v.optional(v.array(ProviderModelsSchema), []),
	/** O nome do provedor padrão. */
	default: v.optional(v.string(), '')
});

export type RunnerModels = v.InferOutput<typeof RunnerModelsSchema>;

export const getRunnerModels = (options?: RequestOptions) =>
	http.get('/runner/models', RunnerModelsSchema, options);

/** Pede ao runner conectado que busque os modelos de novo. A lista nova chega pelo stream de estado. */
export const refreshRunnerModels = () => http.post('/runner/models/refresh', {});
