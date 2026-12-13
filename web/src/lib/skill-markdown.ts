// Lê um SKILL.md: o cabeçalho entre "---" traz nome e descrição; o resto é o conteúdo.
// Cobre só o necessário do YAML: "chave: valor", inclusive em várias linhas.

export function parseSkillMarkdown(text: string) {
	const match = /^---\r?\n([\s\S]*?)\r?\n---\r?\n?([\s\S]*)$/.exec(text);
	if (!match) return { name: '', description: '', body: text.trim() };

	const fields: Record<string, string> = {};
	let key = '';
	for (const line of match[1].split(/\r?\n/)) {
		const start = /^([\w-]+):\s*(.*)$/.exec(line);
		if (start) {
			key = start[1]!;
			// ">" e "|" anunciam que o valor vem nas linhas seguintes.
			fields[key] = /^[>|][+-]?$/.test(start[2]) ? '' : start[2];
		} else if (key && /^\s+\S/.test(line)) {
			fields[key] = `${fields[key]} ${line.trim()}`.trim();
		}
	}
	const clean = (value = '') => value.trim().replace(/^(["'])(.*)\1$/, '$2');

	return {
		name: clean(fields.name),
		description: clean(fields.description),
		body: match[2].trim()
	};
}
