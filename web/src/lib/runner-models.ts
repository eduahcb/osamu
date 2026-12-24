import type { Choice } from '#lib/combobox.ts';
import type { ProviderModels, RunnerModels } from '#lib/types.ts';

/** O nome que a tela mostra para o tipo do provedor. */
export function typeHint(type: string): string {
	return type === 'claude-code' ? 'Claude Code' : 'model API';
}

/**
 * Os provedores do runner. Um server antigo só manda o padrão (`executor`, `models`, `error`):
 * ele vira um provedor sem nome.
 */
export function providersOf(info: RunnerModels | null): ProviderModels[] {
	if (!info) return [];
	if (info.providers.length > 0) return info.providers;
	if (info.models.length === 0 && !info.error) return [];
	return [
		{
			name: info.default,
			type: info.executor === 'claude' ? 'claude-code' : 'openai-compatible',
			models: info.models,
			error: info.error
		}
	];
}

/**
 * O que dizer ao lado do campo de modelo da coluna, a partir do que o runner anunciou.
 * `warn` marca o aviso que merece destaque (provedor ausente ou com erro, ou um modelo fora das listas).
 */
export function describeModels(
	info: RunnerModels | null,
	choice: Choice
): { text: string; warn: boolean } {
	if (!info) return { text: 'Loading the models of the runner…', warn: false };
	const fallback = 'Leave it empty to use the runner default.';
	const providers = providersOf(info);
	const provider = choice.provider.trim();
	const model = choice.model.trim();
	const announced = info.updated_at !== null;

	if (providers.length === 0 && !announced) {
		return { text: `No runner has connected yet: type the model name. ${fallback}`, warn: false };
	}

	if (provider !== '') {
		const chosen = providers.find((item) => item.name === provider);
		if (!chosen) {
			return {
				text: `Provider "${provider}" is not on the runner: runs of this column fail until you add it there (osamu provider add ${provider}) or pick another.`,
				warn: true
			};
		}
		if (chosen.error) {
			return {
				text: `"${provider}" could not list its models: ${chosen.error}. Type the name instead.`,
				warn: true
			};
		}
	}

	// A lista que vale para este modelo: a do provedor escolhido, ou as de todos.
	const scope = provider !== '' ? providers.filter((item) => item.name === provider) : providers;
	const lists = scope.filter((item) => item.models.length > 0);
	const who = scope[0] ?? providers.find((item) => item.name === info.default) ?? providers[0];

	if (model !== '' && lists.length > 0 && !lists.some((item) => item.models.includes(model))) {
		if (who?.type === 'claude-code') {
			// O Claude Code aceita os apelidos da lista e nomes completos de modelos dele, e só dele.
			return {
				text: `"${model}" is not one of ${who.models.join(', ')}: only a full Claude model name works besides these, and the run fails otherwise.`,
				warn: true
			};
		}
		const where = provider !== '' ? `the list of "${provider}"` : 'any provider list';
		return {
			text: `"${model}" is not in ${where}: the run fails if the provider does not know it.`,
			warn: true
		};
	}

	if (provider === '' && model !== '') {
		const owners = providers.filter((item) => item.models.includes(model));
		if (owners.length >= 2) {
			return {
				text: `"${model}" is offered by ${owners.map((item) => item.name).join(' and ')}: the default provider (${info.default}) will be used. Pick one to be explicit.`,
				warn: false
			};
		}
	}

	if (provider === '') {
		const failing = providers.filter((item) => item.error);
		const standard = providers.find((item) => item.name === info.default);
		if (standard?.error && model === '') {
			const text = `The default provider (${standard.name}) could not list its models: ${standard.error}. Type the name instead.`;
			return { text, warn: true };
		}
		if (providers.length > 0 && failing.length === providers.length) {
			return {
				text: `The runner could not list the models: ${failing.map((item) => item.error).join('; ')}. Type the name instead.`,
				warn: true
			};
		}
	}

	if (lists.length === 0) {
		// Executor sem lista ou um provedor que não listou nada.
		const subject = provider !== '' ? `"${provider}" offers` : 'The runner offers';
		return { text: `${subject} no list: type the model name. ${fallback}`, warn: false };
	}

	const total = new Set(lists.flatMap((item) => item.models)).size;
	const count = `${total} model${total === 1 ? '' : 's'}`;
	if (!info.connected) {
		return {
			text: `No runner is connected: ${count} from the last time it connected. ${fallback}`,
			warn: false
		};
	}
	return { text: `${count} from the runner. ${fallback}`, warn: false };
}
