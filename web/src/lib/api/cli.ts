import * as v from 'valibot';
import { http, type RequestOptions } from './http.ts';

/** O que o server tem para baixar: só os arquivos que existem na pasta dele. */
export const CliListingSchema = v.object({
	files: v.array(v.object({ name: v.string(), size: v.number() })),
	checksums: v.boolean()
});

export type CliListing = v.InferOutput<typeof CliListingSchema>;

export const getCli = (options?: RequestOptions) => http.get('/cli', CliListingSchema, options);
