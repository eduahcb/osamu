<!-- Os cards usam svelte-dnd-action (o workflow de skills do agente também). -->
<script lang="ts">
	import { flip } from 'svelte/animate';
	import { dndzone, type DndEvent } from 'svelte-dnd-action';
	import type { Agent, Card, Column, Repository, Run } from '#lib/types.ts';
	import Icon from '#lib/components/icon.svelte';
	import { shortTokens } from '#lib/token-usage.ts';
	import RunAge from './run-age.svelte';
	import RunBadge from './run-badge.svelte';

	interface Props {
		column: Column;
		/** Posição no quadro, a partir de 1: é a ordem do avanço. */
		number: number;
		repositories: Repository[];
		agents: Agent[];
		/** Última execução de cada card. */
		runs: Map<number, Run>;
		/** Tokens já gastos em cada card. */
		usage: Map<number, number>;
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
		number,
		repositories,
		agents,
		runs,
		usage,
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
	const dropTargetStyle = { outline: '2px dashed var(--color-accent)' };
	const rules = {
		manual: { label: 'Manual', icon: 'user' },
		approval: { label: 'Needs approval', icon: 'hand' },
		auto: { label: 'Auto advance', icon: 'zap' }
	} as const;
	let agent = $derived(agents.find((a) => a.id === column.agent_id));
	let rule = $derived(rules[column.advance]);
	let title = $state('');
	// Começa no primeiro repositório e depois mantém a sua escolha.
	let chosen = $state<number>();
	let repositoryId = $derived(chosen ?? repositories[0]?.id);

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
		<span class="number display">{String(number).padStart(2, '0')}</span>
		<input
			class="display"
			value={column.name}
			aria-label="Column name"
			onchange={(event) => onrename(event.currentTarget.value)}
		/>
		<div class="tools">
			<button class="icon" onclick={onleft} disabled={!onleft} aria-label="Move {column.name} left">
				<Icon name="arrow-left" />
			</button>
			<button
				class="icon"
				onclick={onright}
				disabled={!onright}
				aria-label="Move {column.name} right"
			>
				<Icon name="arrow-right" />
			</button>
			<button class="icon danger" onclick={ondelete} aria-label="Delete column {column.name}">
				<Icon name="trash" />
			</button>
		</div>
	</div>

	<button class="agent" onclick={onconfigure} aria-label="Configure {column.name}">
		<span><Icon name="agent" />{agent ? agent.name : 'Add agent'}</span>
		{#if agent}
			<span>
				<Icon name={rule.icon} />{rule.label}{column.produces ? ` · ${column.produces}` : ''}
			</span>
		{/if}
	</button>

	<ul
		use:dndzone={{ items: column.cards, flipDurationMs, type: 'card', dropTargetStyle }}
		onconsider={consider}
		onfinalize={finalize}
	>
		{#each column.cards as card (card.id)}
			{@const run = runs.get(card.id)}
			{@const waiting = run?.review === 'pending'}
			<!-- O clique no card é um atalho: pelo teclado, o título é o botão que abre. -->
			<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
			<li
				class="frame"
				class:waiting
				class:failed={run?.status === 'failed'}
				animate:flip={{ duration: flipDurationMs }}
				onclick={() => onopen(card)}
			>
				<div class="head">
					<button
						class="title"
						aria-label="Open {card.title}"
						onclick={(event) => {
							event.stopPropagation();
							onopen(card);
						}}
					>
						{card.title}
					</button>
					{#if waiting}<span class="turn code">Your turn</span>{/if}
				</div>
				{#if run}<RunBadge {run} />{/if}
				{#if run?.status === 'failed' && run.error}<p class="reason">{run.error}</p>{/if}
				<div class="footer">
					<!-- O endereço vem do runner: só vira link se for https. -->
					{#if card.pr_url.startsWith('https://')}
						<a
							class="pr"
							href={card.pr_url}
							target="_blank"
							rel="external noreferrer"
							aria-label="Open pull request"
							title="Open pull request"
							onclick={(event) => event.stopPropagation()}
						>
							<Icon name="pr" />
						</a>
					{/if}
					{#if run}<RunAge {run} />{/if}
					{#if usage.has(card.id)}
						<span class="usage">{shortTokens(usage.get(card.id)!)}</span>
					{/if}
				</div>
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
			<button disabled={repositoryId === undefined}><Icon name="plus" />Add</button>
		</div>
	</form>
</section>

<style>
	section {
		display: flex;
		flex: 1 0 14rem;
		max-width: 24rem;
		flex-direction: column;
		gap: var(--space-3);
	}

	.heading {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		padding-bottom: var(--space-2);
		border-bottom: var(--px) solid var(--color-border);
	}

	.number {
		color: var(--color-text-muted);
		font-size: var(--font-size-3);
	}

	.heading input {
		flex: 1;
		min-width: 0;
		padding: var(--space-1);
		border-color: transparent;
		background: transparent;
		font-size: var(--font-size-3);
		font-weight: 700;
	}

	.heading input:hover {
		border-color: var(--color-border);
	}

	.tools {
		display: flex;
	}

	.tools .icon {
		padding: var(--space-1);
		color: var(--color-text-muted);
	}

	.tools .danger:hover {
		color: var(--color-danger);
	}

	.agent {
		--frame: transparent;
		display: grid;
		justify-content: stretch;
		gap: var(--space-1);
		margin: 0;
		padding: var(--space-1);
		background: transparent;
		color: var(--color-text-muted);
		font-family: var(--font-body);
		font-size: var(--font-size-1);
		font-weight: 400;
		letter-spacing: 0;
		text-align: left;
	}

	.agent:hover {
		background: var(--color-raised);
	}

	.agent span,
	.row {
		display: flex;
		align-items: center;
		gap: var(--space-2);
	}

	ul {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
		/* altura mínima para conseguir soltar numa coluna vazia */
		min-height: 6rem;
		margin: 0;
		padding: var(--px);
		list-style: none;
	}

	li {
		display: grid;
		gap: var(--space-2);
		padding: var(--space-3) var(--space-4);
		cursor: pointer;
	}

	li:hover {
		--frame: var(--color-border-strong);
	}

	li.waiting {
		--frame: var(--color-accent);
		background: var(--color-accent-wash);
	}

	li.failed {
		--frame: var(--color-danger);
	}

	/* A área de clique é maior que o desenho, sem aumentar o rodapé. */
	.pr {
		display: flex;
		margin: calc(-1 * var(--space-1));
		padding: var(--space-1);
		color: var(--color-accent);
	}

	.pr:hover {
		background: var(--color-raised);
	}

	.head {
		display: flex;
		align-items: start;
		justify-content: space-between;
		gap: var(--space-2);
	}

	.turn {
		flex: none;
		padding: 0 var(--space-2);
		background: var(--color-accent);
		color: var(--color-on-accent);
		font-size: var(--font-size-1);
		text-transform: uppercase;
	}

	/* Em coluna estreita quebra de linha, e os tokens continuam à direita. */
	.footer {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-1) var(--space-3);
		margin-top: var(--space-2);
	}

	.title {
		--frame: transparent;
		justify-content: start;
		margin: 0;
		padding: 0;
		background: transparent;
		font-size: 1.125rem;
		font-weight: 500;
		text-align: left;
		overflow-wrap: anywhere;
	}

	.reason {
		display: -webkit-box;
		margin: 0;
		overflow: hidden;
		color: var(--color-danger);
		font-size: var(--font-size-1);
		-webkit-box-orient: vertical;
		-webkit-line-clamp: 2;
		line-clamp: 2;
		overflow-wrap: anywhere;
	}

	form {
		display: grid;
		gap: var(--space-2);
		padding: 0 var(--px);
	}

	.row select {
		min-width: 0;
	}

	.usage {
		margin-left: auto;
		color: var(--color-text-muted);
		font-size: var(--font-size-1);
		font-variant-numeric: tabular-nums;
	}
</style>
