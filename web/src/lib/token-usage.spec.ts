import { describe, expect, it } from 'vitest';
import { detailedTokens, shortTokens, totalUsage } from './token-usage.ts';
import type { Run } from './types.ts';

const run = (tokens: number, input_tokens: number, output_tokens: number) =>
	({ tokens, input_tokens, output_tokens }) as Run;

describe('token usage', () => {
	it('abrevia no card', () => {
		expect(shortTokens(950)).toBe('950 tokens');
		expect(shortTokens(12_400)).toBe('12.4K tokens');
	});

	it('soma as execuções e separa entrada de saída', () => {
		const total = totalUsage([run(1200, 1000, 200), run(2400, 2000, 400)]);
		expect(detailedTokens(total)).toBe('3,600 tokens (3,000 in · 600 out)');
	});

	it('não inventa a separação de execuções antigas', () => {
		expect(detailedTokens(totalUsage([run(500, 0, 0), run(1200, 1000, 200)]))).toBe('1,700 tokens');
		expect(detailedTokens(run(0, 0, 0))).toBe('0 tokens');
	});
});
