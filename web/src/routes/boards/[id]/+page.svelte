<script lang="ts">
	import { invalidate } from '$app/navigation';
	import { resolve } from '$app/paths';
	import * as cardsApi from '#lib/api/cards.ts';
	import * as columnsApi from '#lib/api/columns.ts';
	import * as runsApi from '#lib/api/runs.ts';
	import CardDialog from '#lib/components/board/card-dialog.svelte';
	import ColumnDialog from '#lib/components/board/column-dialog.svelte';
	import ColumnView from '#lib/components/board/column-view.svelte';
	import NewCardDialog from '#lib/components/board/new-card-dialog.svelte';
	import type { NewCard } from '#lib/components/board/new-card-dialog.svelte';
	import Icon from '#lib/components/icon.svelte';
	import type { Card, Column, ColumnConfig } from '#lib/types.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	// $derived aceita atribuição: o arrastar muda a cópia na hora, e o próximo
	// carregamento do server volta a mandar.
	let columns = $derived(data.view.columns);
	let selected = $state<Card | null>(null);
	let configuring = $state<Column | null>(null);
	// A coluna do card que está sendo criado.
	let adding = $state<number | null>(null);
	let newColumn = $state('');
	let error = $state('');
	// undefined até o server responder, para o aviso não piscar na abertura.
	let runnerConnected = $state<boolean>();
	let dragging = false;
	let runs = $derived(new Map(data.view.runs.map((run) => [run.card_id, run])));
	let usage = $derived(new Map(data.view.usage.map((item) => [item.card_id, item.tokens])));

	// O efeito abre o stream ao entrar na página e o fecha ao sair.
	$effect(() =>
		runsApi.streamState((state) => {
			runnerConnected = state.runner_connected;
			// Recarregar no meio de um arraste desfaria o que você está fazendo.
			if (!dragging) void invalidate('app:board');
		})
	);

	/** Executa uma mudança e recarrega o quadro, mesmo se ela falhar. */
	async function change(action: () => Promise<unknown>) {
		error = '';
		try {
			await action();
		} catch (cause) {
			error = cause instanceof Error ? cause.message : String(cause);
		}
		await invalidate('app:board');
	}

	function setCards(columnId: number, cards: Card[]) {
		columns = columns.map((column) => (column.id === columnId ? { ...column, cards } : column));
	}

	async function createCard(card: NewCard) {
		await cardsApi.createCard(card.columnId, card.title, card.repositoryId, card.description);
		await invalidate('app:board');
	}

	async function addColumn(event: SubmitEvent) {
		event.preventDefault();
		if (!newColumn.trim()) return;
		await change(() => columnsApi.createColumn(data.view.board.id, newColumn));
		newColumn = '';
	}
</script>

<header>
	<h1>{data.view.board.name}</h1>
	{#if data.repositories.length === 0}
		<p><a href={resolve('/repositories')}>Add a repository</a> to create cards.</p>
	{/if}
	<button
		class="primary new"
		disabled={data.repositories.length === 0 || columns.length === 0}
		onclick={() => (adding = columns[0].id)}
	>
		<Icon name="plus" />New card
	</button>
</header>

{#if runnerConnected === false}
	<p class="warning" role="status">
		No runner connected: agents will not start. Run <code>make runner</code>.
	</p>
{/if}

{#if error}<p class="error" role="alert">{error}</p>{/if}

<div class="board">
	{#each columns as column, index (column.id)}
		<ColumnView
			{column}
			number={index + 1}
			repositories={data.repositories}
			{runs}
			{usage}
			ondrag={(active: boolean) => (dragging = active)}
			onreorder={(cards: Card[]) => setCards(column.id, cards)}
			onmove={(cardId: number, position: number) =>
				change(() => cardsApi.moveCard(cardId, column.id, position))}
			onadd={() => (adding = column.id)}
			onrename={(name: string) => change(() => columnsApi.renameColumn(column.id, name))}
			ondelete={() => change(() => columnsApi.deleteColumn(column.id))}
			onleft={index > 0
				? () => change(() => columnsApi.moveColumn(column.id, index - 1))
				: undefined}
			onright={index < columns.length - 1
				? () => change(() => columnsApi.moveColumn(column.id, index + 1))
				: undefined}
			agents={data.agents}
			onconfigure={() => (configuring = column)}
			onopen={(card: Card) => (selected = card)}
		/>
	{/each}

	<form class="new-column" onsubmit={addColumn}>
		<input bind:value={newColumn} placeholder="New column" aria-label="New column name" />
		<button><Icon name="plus" />Add column</button>
	</form>
</div>

{#if adding !== null}
	<NewCardDialog
		{columns}
		repositories={data.repositories}
		agents={data.agents}
		columnId={adding}
		onclose={() => (adding = null)}
		oncreate={createCard}
	/>
{/if}

{#if configuring}
	{@const column = configuring}
	<ColumnDialog
		{column}
		agents={data.agents}
		onclose={() => (configuring = null)}
		onsave={async (config: ColumnConfig) => {
			await columnsApi.configureColumn(column.id, config);
			await invalidate('app:board');
		}}
	/>
{/if}

{#if selected}
	{@const card = selected}
	{@const at = columns.findIndex((c) => c.cards.some((other) => other.id === card.id))}
	<CardDialog
		{card}
		column={columns[at]?.name ?? ''}
		next={columns[at + 1]?.name}
		run={runs.get(card.id)}
		prUrl={columns.flatMap((c) => c.cards).find((c) => c.id === card.id)?.pr_url ?? ''}
		onchanged={() => invalidate('app:board')}
		repositories={data.repositories}
		onclose={() => (selected = null)}
		onsave={(changes: cardsApi.CardChanges) => change(() => cardsApi.updateCard(card.id, changes))}
		ondelete={() => change(() => cardsApi.deleteCard(card.id))}
	/>
{/if}

<style>
	header {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-4);
		padding: var(--space-6) var(--space-6) var(--space-2);
	}

	.new {
		margin-left: auto;
	}

	.error,
	.warning {
		margin: 0;
		padding: 0 var(--space-6);
	}

	/* o que impede o agente de rodar usa a mesma cor das falhas */
	.warning {
		color: var(--color-danger);
	}

	.board {
		display: flex;
		align-items: flex-start;
		gap: var(--space-6);
		overflow-x: auto;
		padding: var(--space-4) var(--space-6) var(--space-8);
	}

	.new-column {
		display: grid;
		flex: 0 0 12rem;
		gap: var(--space-2);
	}
</style>
