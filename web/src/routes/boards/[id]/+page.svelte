<script lang="ts">
	import { invalidate } from '$app/navigation';
	import { resolve } from '$app/paths';
	import * as cardsApi from '#lib/api/cards.ts';
	import * as columnsApi from '#lib/api/columns.ts';
	import AgentDialog from '#lib/components/board/agent-dialog.svelte';
	import CardDialog from '#lib/components/board/card-dialog.svelte';
	import ColumnView from '#lib/components/board/column-view.svelte';
	import type { Card, Column, ColumnAgent } from '#lib/types.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	// $derived aceita atribuição: o arrastar muda a cópia na hora, e o próximo
	// carregamento do server volta a mandar.
	let columns = $derived(data.view.columns);
	let selected = $state<Card | null>(null);
	let configuring = $state<Column | null>(null);
	let newColumn = $state('');
	let error = $state('');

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
</header>

{#if error}<p class="error" role="alert">{error}</p>{/if}

<div class="board">
	{#each columns as column (column.id)}
		<ColumnView
			{column}
			repositories={data.repositories}
			onreorder={(cards: Card[]) => setCards(column.id, cards)}
			onmove={(cardId: number, position: number) =>
				change(() => cardsApi.moveCard(cardId, column.id, position))}
			onadd={(title: string, repositoryId: number) =>
				change(() => cardsApi.createCard(column.id, title, repositoryId))}
			onrename={(name: string) => change(() => columnsApi.renameColumn(column.id, name))}
			ondelete={() => change(() => columnsApi.deleteColumn(column.id))}
			onagent={() => (configuring = column)}
			onopen={(card: Card) => (selected = card)}
		/>
	{/each}

	<form class="new-column" onsubmit={addColumn}>
		<input bind:value={newColumn} placeholder="New column" aria-label="New column name" />
		<button>Add column</button>
	</form>
</div>

{#if configuring}
	{@const column = configuring}
	<AgentDialog
		{column}
		onclose={() => (configuring = null)}
		onsave={(agent: ColumnAgent) => change(() => columnsApi.setColumnAgent(column.id, agent))}
	/>
{/if}

{#if selected}
	{@const card = selected}
	<CardDialog
		{card}
		repositories={data.repositories}
		onclose={() => (selected = null)}
		onsave={(changes: cardsApi.CardChanges) => change(() => cardsApi.updateCard(card.id, changes))}
		ondelete={() => change(() => cardsApi.deleteCard(card.id))}
	/>
{/if}

<style>
	header {
		display: flex;
		align-items: baseline;
		gap: var(--space-4);
		padding: 0 var(--space-4);
	}

	h1 {
		font-size: var(--font-size-3);
	}

	.error {
		padding: 0 var(--space-4);
	}

	.board {
		display: flex;
		align-items: flex-start;
		gap: var(--space-4);
		overflow-x: auto;
		padding: var(--space-4);
	}

	.new-column {
		display: grid;
		flex: 0 0 14rem;
		gap: var(--space-2);
	}
</style>
