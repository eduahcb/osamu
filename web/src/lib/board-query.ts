/** A busca e a página vivem na URL, para recarregar e voltar sem perdê-las. */
export function boardQuery(q: string, page: number): string {
	const params = new URLSearchParams();
	if (q) params.set('q', q);
	if (page > 1) params.set('page', String(page));
	const query = params.toString();
	return query ? `?${query}` : '';
}

/** Um "page" digitado errado na URL vira a primeira página. */
export function pageFrom(value: string | null): number {
	const page = Number(value);
	return Number.isInteger(page) && page >= 1 && page <= 1_000_000 ? page : 1;
}
