/**
 * As opções que a lista mostra. Ao abrir, todas (é para isso que se abre: ver o que mais há);
 * depois que a pessoa digita, só as que contêm o texto.
 */
export function visibleOptions(options: string[], value: string, typed: boolean): string[] {
	const text = value.trim().toLowerCase();
	if (!typed || text === '') return options;
	return options.filter((option) => option.toLowerCase().includes(text));
}

/** A opção que abre destacada: a do valor atual, se estiver na lista; senão, nenhuma. */
export function initialActive(shown: string[], value: string): number {
	return shown.indexOf(value.trim());
}

/** Anda pela lista, dando a volta nas pontas. Sem opções, não há onde ficar (-1). */
export function moveActive(current: number, step: 1 | -1, count: number): number {
	if (count === 0) return -1;
	if (current < 0) return step === 1 ? 0 : count - 1;
	return (current + step + count) % count;
}
