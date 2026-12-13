<!-- Único componente que conhece o svelte-dnd-action: trocar de biblioteca é mexer aqui. -->
<script lang="ts">
	import { flip } from 'svelte/animate';
	import { dndzone, type DndEvent } from 'svelte-dnd-action';
	import type { Card, Column } from '#lib/types.ts';

	interface Props {
		column: Column;
		/** A ordem mudou na tela. */
		onreorder: (cards: Card[]) => void;
		/** Um card foi solto nesta coluna. */
		onmove: (cardId: number, position: number) => void;
		onadd: (title: string) => Promise<void>;
		onrename: (name: string) => void;
		ondelete: () => void;
		onopen: (card: Card) => void;
	}

	let { column, onreorder, onmove, onadd, onrename, ondelete, onopen }: Props = $props();

	const flipDurationMs = 150;
	let title = $state('');

	function consider(event: CustomEvent<DndEvent<Card>>) {
		onreorder(event.detail.items);
	}

	function finalize(event: CustomEvent<DndEvent<Card>>) {
		const { items, info } = event.detail;
		onreorder(items);
		// O evento chega na origem e no destino; só o destino tem o card.
		const position = items.findIndex((card) => String(card.id) === String(info.id));
		if (position >= 0) onmove(Number(info.id), position);
	}

	async function add(event: SubmitEvent) {
		event.preventDefault();
		if (!title.trim()) return;
		await onadd(title);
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
		<button class="danger" onclick={ondelete} aria-label="Delete column {column.name}">×</button>
	</div>

	<ul
		use:dndzone={{ items: column.cards, flipDurationMs, type: 'card' }}
		onconsider={consider}
		onfinalize={finalize}
	>
		{#each column.cards as card (card.id)}
			<li animate:flip={{ duration: flipDurationMs }}>
				<span>{card.title}</span>
				<button onclick={() => onopen(card)}>Edit</button>
			</li>
		{/each}
	</ul>

	<form onsubmit={add}>
		<input bind:value={title} placeholder="New card" aria-label="New card title" />
		<button>Add</button>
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

	.heading,
	form,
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
