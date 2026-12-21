// O que a aba MCP mostra: como ligar um assistente ao Osamu e o que ele pode fazer.
import tools from '../../../docs/mcp-tools.json';

export interface McpTool {
	name: string;
	description: string;
	/** `read` só consulta; `action` muda alguma coisa. */
	kind: 'read' | 'action';
}

export interface Snippet {
	title: string;
	detail: string;
	text: string;
}

/** As ferramentas vêm do arquivo que um teste do Go confere contra o servidor MCP. */
export const mcpTools = tools as McpTool[];

export function groupTools(list: McpTool[] = mcpTools) {
	return {
		read: list.filter((t) => t.kind === 'read'),
		action: list.filter((t) => t.kind === 'action')
	};
}

/** Nenhum trecho leva chave de API: o `osamu mcp` usa a do `osamu login`. */
export function connectSnippets(): Snippet[] {
	return [
		{
			title: 'Claude Code',
			detail: 'Adds the server for all your projects.',
			text: 'claude mcp add --scope user osamu -- osamu mcp'
		},
		{
			title: 'Cursor and other clients',
			detail: 'Add this to the MCP servers of the client (in Cursor, ~/.cursor/mcp.json).',
			text: JSON.stringify({ mcpServers: { osamu: { command: 'osamu', args: ['mcp'] } } }, null, 2)
		}
	];
}
