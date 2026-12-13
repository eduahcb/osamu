// Variáveis de ambiente do front. Só o que for public chega ao navegador.
import { defineEnvVars } from '@sveltejs/kit/env';
import * as v from 'valibot';

export const variables = defineEnvVars({
	API_URL: {
		public: true,
		// gravada no build: mudou o valor, é preciso gerar de novo
		static: true,
		description: 'Endereço do server do Osamu, sem /api no fim',
		schema: v.pipe(
			v.optional(v.string(), 'http://127.0.0.1:8080'),
			v.url('API_URL precisa ser uma URL'),
			v.transform((url) => url.replace(/\/+$/, ''))
		)
	}
});
