import type { RunnerModels } from '#lib/types.ts';

/**
 * O que dizer ao lado do campo de modelo da coluna, a partir do que o runner anunciou.
 * `warn` marca o aviso que merece destaque (o modelo digitado não está na lista, ou a lista falhou).
 */
export function describeModels(
	info: RunnerModels | null,
	model: string
): { text: string; warn: boolean } {
	if (!info) return { text: 'Loading the models of the runner…', warn: false };
	const fallback = 'Leave it empty to use the runner default.';

	if (info.error) {
		const who = info.connected ? 'The runner' : 'The runner, last time it connected,';
		return {
			text: `${who} could not list the models: ${info.error}. Type the name instead.`,
			warn: true
		};
	}
	if (info.models.length === 0) {
		// Executor sem lista (claude) ou um runner que ainda não anunciou nada.
		const text = info.updated_at
			? 'The runner offers no list: type the model name.'
			: 'No runner has connected yet: type the model name.';
		return { text: `${text} ${fallback}`, warn: false };
	}

	const known = info.models.includes(model.trim());
	if (model.trim() !== '' && !known) {
		if (info.executor === 'claude') {
			// O Claude Code aceita os apelidos da lista e nomes completos de modelos dele, e só dele.
			return {
				text: `"${model.trim()}" is not one of ${info.models.join(', ')}: only a full Claude model name works besides these, and the run fails otherwise.`,
				warn: true
			};
		}
		return {
			text: `"${model.trim()}" is not in the runner list: the run fails if the provider does not know it.`,
			warn: true
		};
	}
	const count = `${info.models.length} model${info.models.length === 1 ? '' : 's'}`;
	if (!info.connected) {
		return {
			text: `No runner is connected: ${count} from the last time it connected. ${fallback}`,
			warn: false
		};
	}
	return { text: `${count} from the runner. ${fallback}`, warn: false };
}
