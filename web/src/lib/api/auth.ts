import * as v from 'valibot';
import { ApiError, http, type RequestOptions } from './http.ts';

export const UserSchema = v.object({
	id: v.number(),
	name: v.string(),
	email: v.string(),
	image: v.string()
});

export type User = v.InferOutput<typeof UserSchema>;

/** Quem está logado, ou null sem sessão. Qualquer outro erro continua sendo erro. */
export async function getMe(options?: RequestOptions): Promise<User | null> {
	try {
		return await http.get('/me', UserSchema, options);
	} catch (error) {
		if (error instanceof ApiError && error.status === 401) return null;
		throw error;
	}
}

/** O login é uma navegação inteira: o navegador sai para o Google e volta pelo server. */
export const loginUrl = () => http.url('/auth/google');

export const logout = () => http.post('/auth/logout', undefined);
