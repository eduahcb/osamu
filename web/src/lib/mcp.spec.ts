import { describe, expect, it } from 'vitest';
import { connectSnippets, groupTools, mcpTools } from './mcp.ts';

describe('mcp', () => {
	it('lists the tools by what they do, reading before acting', () => {
		const { read, action } = groupTools();
		expect(read.map((t) => t.name)).toContain('get_card');
		expect(action.map((t) => t.name)).toEqual(expect.arrayContaining(['create_card', 'move_card']));
		expect(read.length + action.length).toBe(mcpTools.length);
	});

	it('has no tool that deletes anything', () => {
		expect(mcpTools.some((t) => t.name.includes('delete'))).toBe(false);
	});

	it('gives every tool a description', () => {
		for (const tool of mcpTools) expect(tool.description.length).toBeGreaterThan(10);
	});

	it('never puts an API key in a snippet', () => {
		for (const snippet of connectSnippets()) expect(snippet.text).not.toMatch(/osu_|--key|Bearer/);
	});

	it('gives the client a command it can run, and valid JSON', () => {
		const [claude, other] = connectSnippets();
		expect(claude.text).toBe('claude mcp add --scope user osamu -- osamu mcp');
		expect(JSON.parse(other.text)).toEqual({
			mcpServers: { osamu: { command: 'osamu', args: ['mcp'] } }
		});
	});
});
