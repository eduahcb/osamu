<script lang="ts">
	import { resolve } from '$app/paths';
	import Icon from '#lib/components/icon.svelte';
	import type { Step } from '#lib/setup.ts';

	let { steps, oncreate }: { steps: Step[]; oncreate: () => void } = $props();

	const pages = {
		repository: ['/repositories', 'Add repository'],
		skill: ['/skills', 'Write a skill'],
		agent: ['/agents', 'Create agent']
	} as const;
</script>

<ol>
	{#each steps as step, index (step.id)}
		<li class={step.state} class:frame={step.state === 'now'}>
			<span class="number display">{String(index + 1).padStart(2, '0')}</span>
			<Icon name={step.id} size={32} />
			<div>
				<h2>{step.title}</h2>
				<p>{step.detail}</p>
			</div>
			<span class="status">
				{#if step.state === 'done'}
					<Icon name="check" />{step.count} added
				{:else if step.id !== 'board' && step.state !== 'next'}
					<a href={resolve(pages[step.id][0])}>{pages[step.id][1]}</a>
				{:else if step.id === 'board' && step.state === 'now'}
					<button class="primary" onclick={oncreate}>Create board</button>
				{:else}
					Later
				{/if}
			</span>
		</li>
	{/each}
</ol>

<style>
	ol {
		display: grid;
		gap: var(--space-4);
		margin: var(--space-6) var(--px);
		padding: 0;
		list-style: none;
	}

	li {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-4);
		padding: var(--space-4);
		background: var(--color-surface);
	}

	li.now {
		--frame: var(--color-accent);
		background: var(--color-accent-wash);
	}

	li.next {
		background: transparent;
		border: var(--px) dashed var(--color-border);
		color: var(--color-text-muted);
	}

	div {
		flex: 1;
		min-width: 14rem;
	}

	h2 {
		margin: 0;
	}

	p {
		margin: 0;
		color: var(--color-text-muted);
		font-size: var(--font-size-1);
	}

	.number {
		color: var(--color-text-muted);
		font-size: var(--font-size-3);
	}

	.status {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		font-size: var(--font-size-1);
	}

	.done .status {
		color: var(--color-accent);
	}
</style>
