<!-- Único componente que conhece o svelte-dnd-action: trocar de biblioteca é mexer aqui. -->
<script lang="ts">
	import { flip } from 'svelte/animate';
	import { dndzone, type DndEvent } from 'svelte-dnd-action';
	import type { Agent, Card, Column, Repository, Run } from '#lib/types.ts';
	import RunBadge from './run-badge.svelte';

	interface Props {
		column: Column;
		repositories: Repository[];
		agents: Agent[];
		/** Última execução de cada card. */
		runs: Map<number, Run>;
		ondrag: (active: boolean) => void;
		/** A ordem mudou na tela. */
		onreorder: (cards: Card[]) => void;
		/** Um card foi solto nesta coluna. */
		onmove: (cardId: number, position: number) => void;
		onadd: (title: string, repositoryId: number) => Promise<void>;
		onrename: (name: string) => void;
		ondelete: () => void;
		/** Troca de lugar com a vizinha; ausente se não houver. */
		onleft: (() => void) | undefined;
		onright: (() => void) | undefined;
		onconfigure: () => void;
		onopen: (card: Card) => void;
	}

	let {
		column,
		repositories,
		agents,
		runs,
		ondrag,
		onreorder,
		onmove,
		onadd,
		onrename,
		ondelete,
		onleft,
		onright,
		onconfigure,
		onopen
	}: Props = $props();

	const flipDurationMs = 150;
	const rules = { manual: '', approval: 'approval', auto: 'auto' };
	// Resumo da coluna: agente · documento · como avança.
	let summary = $derived.by(() => {
		const agent = agents.find((a) => a.id === column.agent_id);
		if (!agent) return 'Add agent';
		return [`● ${agent.name}`, column.produces, rules[column.advance]].filter(Boolean).join(' · ');
	});
	let title = $state('');
	// Começa no primeiro repositório e depois mantém a sua escolha.
	let chosen = $state<number>();
	let repositoryId = $derived(chosen ?? repositories[0]?.id);
	let names = $derived(new Map(repositories.map((repository) => [repository.id, repository.name])));

	function consider(event: CustomEvent<DndEvent<Card>>) {
		ondrag(true);
		onreorder(event.detail.items);
	}

	function finalize(event: CustomEvent<DndEvent<Card>>) {
		ondrag(false);
		const { items, info } = event.detail;
		onreorder(items);
		// O evento chega na origem e no destino; só o destino tem o card.
		const position = items.findIndex((card) => String(card.id) === String(info.id));
		if (position >= 0) onmove(Number(info.id), position);
	}

	async function add(event: SubmitEvent) {
		event.preventDefault();
		if (!title.trim() || repositoryId === undefined) return;
		await onadd(title, repositoryId);
		title = '';
	}
</script>

<section aria-label={column.name}>
	<div class="heading">
		<input
			value={column.name}
			aria-label="Column name"
			onchange={(event) => onrename(event.currentTarget.value)}
		/>
		<button onclick={onleft} disabled={!onleft} aria-label="Move {column.name} left">←</button>
		<button onclick={onright} disabled={!onright} aria-label="Move {column.name} right">→</button>
		<button class="danger" onclick={ondelete} aria-label="Delete column {column.name}">×</button>
	</div>

	<button class="agent" onclick={onconfigure} aria-label="Configure {column.name}">
		{summary}
	</button>

	<ul
		use:dndzone={{ items: column.cards, flipDurationMs, type: 'card' }}
		onconsider={consider}
		onfinalize={finalize}
	>
		{#each column.cards as card (card.id)}
			{@const run = runs.get(card.id)}
			<li animate:flip={{ duration: flipDurationMs }}>
				<div class="summary">
					<span class="title">{card.title}</span>
					<small>#{card.id} · {names.get(card.repository_id)}{card.pr_url ? ' · PR' : ''}</small>
					{#if run}<RunBadge {run} />{/if}
				</div>
				<button onclick={() => onopen(card)}>Open</button>
			</li>
		{/each}
	</ul>

	<form onsubmit={add}>
		<input bind:value={title} placeholder="New card" aria-label="New card title" />
		<div class="row">
			<select
				aria-label="Repository"
				value={repositoryId}
				onchange={(event) => (chosen = Number(event.currentTarget.value))}
			>
				{#each repositories as repository (repository.id)}
					<option value={repository.id}>{repository.name}</option>
				{/each}
			</select>
			<button disabled={repositoryId === undefined}>Add</button>
		</div>
	</form>
</section>

<style>
	section {
		display: flex;
		flex: 0 0 18rem;
		flex-direction: column;
		gap: var(--space-2);
		padding: var(--space-3);
		border: 1px solid var(--color-border);
		border-radius: var(--radius-2);
	}

	form,
	.summary {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
	}

	.summary small {
		color: var(--color-text-muted);
	}

	.heading,
	.row,
	li {
		display: flex;
		align-items: center;
		gap: var(--space-2);
	}

	.heading input {
		border-color: transparent;
		background: transparent;
		font-weight: 600;
	}

	.agent {
		text-align: left;
		font-size: var(--font-size-1);
	}

	ul {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
		/* altura mínima para conseguir soltar numa coluna vazia */
		min-height: 4rem;
		margin: 0;
		padding: 0;
		list-style: none;
	}

	li {
		justify-content: space-between;
		padding: var(--space-3);
		border: 1px solid var(--color-border);
		border-radius: var(--radius-1);
		background: var(--color-surface);
	}

	li button {
		font-size: var(--font-size-1);
	}
</style>
