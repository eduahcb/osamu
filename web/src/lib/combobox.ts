/** Um grupo de opções (um provedor). Sem `label`, as opções aparecem sem cabeçalho. */
export interface Group {
	name: string;
	label: string;
	hint: string;
	options: string[];
}

/** O que a pessoa escolheu: provedor (vazio: o runner decide) e modelo. */
export interface Choice {
	provider: string;
	model: string;
}

export type Row =
	| { kind: 'group'; key: string; label: string; hint: string }
	| { kind: 'option'; key: string; group: string; option: string; index: number };

const SEPARATOR = ' › ';

/** O texto do campo para uma escolha: `provedor › modelo`, só o modelo, ou vazio. */
export function formatChoice({ provider, model }: Choice): string {
	const name = provider.trim();
	const text = model.trim();
	if (name === '') return text;
	return `${name}${SEPARATOR}${text}`;
}

/**
 * O contrário: o que a pessoa digitou ou colou. `provedor › modelo` com um provedor conhecido
 * escolhe os dois; qualquer outro texto é um modelo livre, e o provedor fica vazio (o runner decide).
 */
export function parseChoice(text: string, providers: string[]): Choice {
	const trimmed = text.trim();
	const at = trimmed.indexOf('›');
	if (at > 0) {
		const provider = trimmed.slice(0, at).trim();
		if (providers.includes(provider)) {
			return { provider, model: trimmed.slice(at + 1).trim() };
		}
	}
	return { provider: '', model: trimmed };
}

/**
 * As linhas que a lista mostra: cabeçalho de grupo e opções, em ordem. Ao abrir, todas (é para isso
 * que se abre: ver o que mais há); depois que a pessoa digita, só as que contêm o texto, no nome do
 * modelo ou em `provedor › modelo`. Grupo sem opção visível não aparece.
 */
export function buildRows(groups: Group[], text: string, typed: boolean): Row[] {
	const needle = text.trim().toLowerCase();
	const filter = typed && needle !== '';
	const rows: Row[] = [];
	let index = 0;
	for (const group of groups) {
		const options = filter
			? group.options.filter((option) =>
					(group.name === '' ? option : formatChoice({ provider: group.name, model: option }))
						.toLowerCase()
						.includes(needle)
				)
			: group.options;
		if (options.length === 0) continue;
		if (group.label !== '') {
			rows.push({ kind: 'group', key: `g:${group.name}`, label: group.label, hint: group.hint });
		}
		for (const option of options) {
			rows.push({
				kind: 'option',
				key: `o:${group.name}:${option}`,
				group: group.name,
				option,
				index: index++
			});
		}
	}
	return rows;
}

/** As opções (sem os cabeçalhos): é por elas que o teclado anda. */
export function optionsOf(rows: Row[]): Extract<Row, { kind: 'option' }>[] {
	return rows.filter((row) => row.kind === 'option');
}

/** A opção é a da escolha atual? Sem provedor na escolha, vale o modelo de qualquer grupo. */
export function isChosen(row: Extract<Row, { kind: 'option' }>, choice: Choice): boolean {
	const model = choice.model.trim();
	return (
		model !== '' &&
		row.option === model &&
		(choice.provider === '' || row.group === choice.provider)
	);
}

/** A opção que abre destacada: a da escolha atual, se estiver na lista; senão, nenhuma. */
export function initialActive(rows: Row[], choice: Choice): number {
	return optionsOf(rows).findIndex((row) => isChosen(row, choice));
}

/** Anda pela lista, dando a volta nas pontas. Sem opções, não há onde ficar (-1). */
export function moveActive(current: number, step: 1 | -1, count: number): number {
	if (count === 0) return -1;
	if (current < 0) return step === 1 ? 0 : count - 1;
	return (current + step + count) % count;
}
