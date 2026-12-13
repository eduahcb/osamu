<!-- As skills do agente, na ordem em que ele segue. Arraste, ou use o teclado: Espaço e setas. -->
<script lang="ts">
	import { flip } from 'svelte/animate';
	import { dndzone, type DndEvent } from 'svelte-dnd-action';
	import Icon from '#lib/components/icon.svelte';
	import type { Skill } from '#lib/types.ts';

	interface Props {
		skills: Skill[];
		ids: number[];
		onview: (id: number) => void;
		onadd: () => void;
	}

	let { skills, ids = $bindable(), onview, onadd }: Props = $props();

	const flipDurationMs = 150;
	const dropTargetStyle = { outline: '2px dashed var(--color-accent)' };

	// Segue "ids"; enquanto você arrasta, a biblioteca manda a ordem provisória.
	let items = $derived(ids.flatMap((id) => skills.filter((s) => s.id === id)));

	function consider(event: CustomEvent<DndEvent<Skill>>) {
		items = event.detail.items;
	}

	function finalize(event: CustomEvent<DndEvent<Skill>>) {
		items = event.detail.items;
		ids = items.map((s) => s.id);
	}
</script>

<section aria-label="Skills">
	<h2>Skills</h2>
	<ol
		aria-label="Workflow"
		use:dndzone={{ items, flipDurationMs, type: 'skill', dropTargetStyle }}
		onconsider={consider}
		onfinalize={finalize}
	>
		{#each items as skill, index (skill.id)}
			<!-- O clique no card é um atalho: pelo teclado, o botão View abre. -->
			<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
			<li
				class="frame"
				animate:flip={{ duration: flipDurationMs }}
				onclick={() => onview(skill.id)}
			>
				<span class="step code">{index + 1}</span>
				<div class="summary">
					<strong>{skill.name}</strong>
					<small>{skill.description}</small>
				</div>
				<button
					type="button"
					class="icon"
					aria-label="View {skill.name}"
					onclick={(event) => {
						event.stopPropagation();
						onview(skill.id);
					}}
				>
					<Icon name="arrow-right" />
				</button>
			</li>
		{/each}
	</ol>
	{#if ids.length === 0}<p>No skills yet: the agent only follows the instructions.</p>{/if}
	<button type="button" onclick={onadd}><Icon name="plus" />Add skill</button>
</section>

<style>
	section {
		max-width: 46rem;
		display: grid;
		gap: var(--space-3);
		justify-items: start;
	}

	h2,
	p {
		margin: 0;
	}

	p {
		color: var(--color-text-muted);
		font-size: var(--font-size-1);
	}

	ol {
		justify-self: stretch;
		display: grid;
		gap: var(--space-6);
		min-height: var(--space-4);
		margin: 0;
		padding: var(--px);
		list-style: none;
	}

	li {
		position: relative;
		display: flex;
		align-items: center;
		gap: var(--space-3);
		padding: var(--space-3);
		cursor: grab;
	}

	/* o fio que liga um passo ao seguinte */
	li + li::before {
		content: '';
		position: absolute;
		bottom: calc(100% + var(--px));
		left: 50%;
		width: var(--px);
		height: calc(var(--space-6) - 2 * var(--px));
		background: var(--color-border-strong);
	}

	.summary {
		flex: 1;
		min-width: 0;
	}
</style>
