import type { Run } from './types.ts';

const compact = new Intl.NumberFormat('en', { notation: 'compact', maximumFractionDigits: 1 });
const full = new Intl.NumberFormat('en');

/** Curto, para o card: "12.4K tokens". */
export const shortTokens = (tokens: number) => `${compact.format(tokens)} tokens`;

/** Completo, com entrada e saída quando as duas explicam o total. */
export function detailedTokens(
	usage: Pick<Run, 'tokens' | 'input_tokens' | 'output_tokens'>
): string {
	const total = `${full.format(usage.tokens)} tokens`;
	if (usage.tokens === 0 || usage.input_tokens + usage.output_tokens !== usage.tokens) return total;
	return `${total} (${full.format(usage.input_tokens)} in · ${full.format(usage.output_tokens)} out)`;
}

export function totalUsage(runs: Run[]) {
	const total = { tokens: 0, input_tokens: 0, output_tokens: 0 };
	for (const run of runs) {
		total.tokens += run.tokens;
		total.input_tokens += run.input_tokens;
		total.output_tokens += run.output_tokens;
	}
	return total;
}
