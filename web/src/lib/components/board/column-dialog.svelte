<script lang="ts">
	import { untrack } from 'svelte';
	import { getRunnerModels, refreshRunnerModels } from '#lib/api/runner.ts';
	import { streamState } from '#lib/api/runs.ts';
	import Combobox from '#lib/components/combobox.svelte';
	import { formatChoice, parseChoice, type Group } from '#lib/combobox.ts';
	import { describeModels, providersOf, typeHint } from '#lib/runner-models.ts';
	import type { Agent, Column, ColumnConfig, RunnerModels } from '#lib/types.ts';

	interface Props {
		column: Column;
		agents: Agent[];
		onclose: () => void;
		/** Rejeita se o server recusar; o diálogo continua aberto. */
		onsave: (config: ColumnConfig) => Promise<void>;
	}

	let { column, agents, onclose, onsave }: Props = $props();

	let agentId = $state(untrack(() => column.agent_id));
	let produces = $state(untrack(() => column.produces));
	let advance = $state(untrack(() => column.advance));
	// O texto do campo é a fonte da escolha: `provedor › modelo` escolhe os dois, e um nome livre deixa
	// o provedor vazio (o runner decide).
	let text = $state(
		untrack(() => formatChoice({ provider: column.provider, model: column.model }))
	);
	let error = $state('');

	// O que o runner anunciou, e se estamos esperando uma lista nova.
	let runner = $state<RunnerModels | null>(null);
	let refreshing = $state(false);
	let providers = $derived(providersOf(runner));
	// O provedor que a coluna já tem conta mesmo que o runner não o anuncie (para o aviso).
	let names = $derived([...providers.map((item) => item.name), column.provider].filter(Boolean));
	let choice = $derived(parseChoice(text, names));
	let hint = $derived(describeModels(runner, choice));
	let groups = $derived<Group[]>(
		providers.map((item) => ({
			name: item.name,
			label:
				item.name === '' ? '' : item.name + (item.name === runner?.default ? ' (default)' : ''),
			hint: item.name === '' ? '' : typeHint(item.type),
			options: item.models
		}))
	);

	async function load() {
		try {
			runner = await getRunnerModels();
		} catch {
			// Sem a lista, o campo continua aceitando o nome digitado.
		}
	}

	// Carrega ao abrir e de novo a cada mudança de estado: o anúncio do runner chega por lá.
	$effect(() => {
		void load();
		return streamState(() => {
			refreshing = false;
			void load();
		});
	});

	async function refresh() {
		error = '';
		refreshing = true;
		try {
			await refreshRunnerModels();
			// A resposta chega pelo stream; se não vier, não deixa o item preso.
			setTimeout(() => (refreshing = false), 15_000);
		} catch (cause) {
			refreshing = false;
			error = cause instanceof Error ? cause.message : String(cause);
		}
	}

	function open(dialog: HTMLDialogElement) {
		dialog.showModal();
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		try {
			await onsave({
				agent_id: agentId,
				produces,
				advance,
				provider: agentId === null ? '' : choice.provider,
				model: agentId === null ? '' : choice.model
			});
			onclose();
		} catch (cause) {
			error = cause instanceof Error ? cause.message : String(cause);
		}
	}
</script>

<dialog class="modal" {@attach open} {onclose} aria-label="Configure column">
	<form onsubmit={save}>
		<h2>{column.name}</h2>
		<label>
			Agent
			<select bind:value={agentId}>
				<option value={null}>No agent</option>
				{#each agents as agent (agent.id)}
					<option value={agent.id}>{agent.name}</option>
				{/each}
			</select>
		</label>
		{#if agentId === null}
			<p role="status">Choose an agent to enable the options below.</p>
		{/if}
		<Combobox
			label="Model"
			bind:value={text}
			{choice}
			{groups}
			onpick={(provider: string, model: string) => (text = formatChoice({ provider, model }))}
			placeholder="Runner default"
			disabled={agentId === null}
			action={runner?.connected
				? {
						label: 'Refresh list',
						busyLabel: 'Asking the runner…',
						busy: refreshing,
						disabled: agentId === null,
						run: refresh
					}
				: undefined}
		/>
		<small class:error={hint.warn} role="status">{hint.text}</small>
		<label>
			Produces
			<input bind:value={produces} placeholder="Plan" disabled={agentId === null} />
			<small>Optional. A markdown field the agent fills in on the card.</small>
		</label>
		<label>
			When the agent finishes
			<select bind:value={advance} disabled={agentId === null}>
				<option value="manual">Stay in this column</option>
				<option value="approval">Wait for my approval, then advance</option>
				<option value="auto">Advance automatically</option>
			</select>
		</label>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<div class="actions">
			<button type="button" onclick={onclose}>Cancel</button>
			<button class="primary">Save</button>
		</div>
	</form>
</dialog>
