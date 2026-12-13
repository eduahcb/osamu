import { describe, expect, it } from 'vitest';
import { parseSkillMarkdown } from './skill-markdown.ts';

describe('parseSkillMarkdown', () => {
	it('separa o cabeçalho do conteúdo', () => {
		const text = '---\nname: plano\ndescription: "Como planejar"\n---\n\n# Passos\n';
		expect(parseSkillMarkdown(text)).toEqual({
			name: 'plano',
			description: 'Como planejar',
			body: '# Passos'
		});
	});

	it('junta descrição em várias linhas', () => {
		const text = '---\nname: x\ndescription: >\n  uma linha\n  e outra\n---\ncorpo';
		expect(parseSkillMarkdown(text).description).toBe('uma linha e outra');
	});

	it('aceita arquivo sem cabeçalho', () => {
		expect(parseSkillMarkdown('só o corpo').body).toBe('só o corpo');
	});
});
