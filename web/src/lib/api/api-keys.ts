import * as v from 'valibot';
import { http, type RequestOptions } from './http.ts';

export const ApiKeySchema = v.object({
	id: v.number(),
	name: v.string(),
	last4: v.string(),
	expires_at: v.nullable(v.string()),
	revoked_at: v.nullable(v.string()),
	last_used_at: v.nullable(v.string()),
	created_at: v.string()
});

/** A resposta da criação é a única que traz a chave inteira. */
export const CreatedApiKeySchema = v.object({ ...ApiKeySchema.entries, key: v.string() });

export const ApiKeyInputSchema = v.object({
	name: v.pipe(
		v.string(),
		v.trim(),
		v.nonEmpty('Name is required'),
		v.maxLength(80, 'Name is too long')
	),
	/** Null é "nunca vence". */
	expires_in_days: v.nullable(v.number())
});

export type ApiKey = v.InferOutput<typeof ApiKeySchema>;
export type CreatedApiKey = v.InferOutput<typeof CreatedApiKeySchema>;
export type ApiKeyInput = v.InferOutput<typeof ApiKeyInputSchema>;

export const listApiKeys = (options?: RequestOptions) =>
	http.get('/api-keys', v.array(ApiKeySchema), options);

export async function createApiKey(input: ApiKeyInput): Promise<CreatedApiKey> {
	return v.parse(CreatedApiKeySchema, await http.post('/api-keys', input));
}

export const revokeApiKey = (id: number) => http.delete(`/api-keys/${id}`);
