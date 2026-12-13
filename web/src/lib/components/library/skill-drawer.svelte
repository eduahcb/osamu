<!-- Painel à direita: ver uma skill, ou procurar uma para pôr no workflow. -->
<script lang="ts">
	import { untrack } from 'svelte';
	import Icon from '#lib/components/icon.svelte';
	import Markdown from '#lib/components/markdown.svelte';
	import type { Skill } from '#lib/types.ts';

	interface Props {
		skills: Skill[];
		/** As que o agente já usa. */
		added: number[];
		/** A skill a mostrar; sem ela, a drawer serve para adicionar. */
		viewing?: number;
		onadd: (id: number) => void;
		onremove: (id: number) => void;
		onclose: () => void;
	}

	let { skills, added, viewing, onadd, onremove, onclose }: Props = $props();

	let term = $state('');
	let selected = $state(untrack(() => viewing));
	let found = $derived(
		skills.filter((s) => s.name.toLowerCase().includes(term.trim().toLowerCase()))
	);
	let skill = $derived(skills.find((s) => s.id === selected));
	let title = $derived(viewing === undefined ? 'Add skill' : (skill?.name ?? 'Skill'));

	// showModal() dá foco preso, fundo escurecido e fechamento com Esc.
	function open(dialog: HTMLDialogElement) {
		dialog.showModal();
	}
</script>

<dialog class="drawer" {@attach open} {onclose} aria-label={title}>
	<header>
		<h2>{title}</h2>
		<button type="button" class="icon" aria-label="Close" onclick={onclose}>
			<Icon name="close" />
		</button>
	</header>

	{#if viewing === undefined}
		<input type="search" placeholder="Search skills" aria-label="Search skills" bind:value={term} />
		<ul>
			{#each found as option (option.id)}
				<li>
					<button
						type="button"
						aria-pressed={selected === option.id}
						onclick={() => (selected = option.id)}
					>
						<span>{option.name}</span>
						{#if added.includes(option.id)}<small>Added</small>{/if}
					</button>
				</li>
			{:else}
				<li>No skill matches.</li>
			{/each}
		</ul>
	{/if}

	{#if skill}
		<article aria-label="Preview of {skill.name}">
			<p><strong>{skill.name}</strong> <small>v{skill.version}</small></p>
			<p>{skill.description}</p>
			{#if skill.references.length > 0}
				<p><small>Files: {skill.references.map((r) => r.name).join(', ')}</small></p>
			{/if}
			<div class="body"><Markdown source={skill.body} /></div>
		</article>

		<footer>
			{#if viewing !== undefined}
				<button type="button" class="danger" onclick={() => onremove(skill.id)}>
					Remove from agent
				</button>
			{:else}
				<button
					type="button"
					class="primary"
					disabled={added.includes(skill.id)}
					onclick={() => onadd(skill.id)}
				>
					Add to workflow
				</button>
			{/if}
		</footer>
	{/if}
</dialog>

<style>
	.drawer {
		width: min(36rem, 100vw);
		height: 100dvh;
		max-height: 100dvh;
		margin: 0 0 0 auto;
		padding: var(--space-4) var(--space-6);
		border: 0;
		border-left: var(--px) solid var(--color-border);
		background: var(--color-surface);
		color: var(--color-text);
	}

	.drawer[open] {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
	}

	.drawer::backdrop {
		background: rgb(0 0 0 / 65%);
	}

	header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-3);
	}

	h2 {
		margin: 0;
		overflow-wrap: anywhere;
	}

	ul {
		flex: none;
		max-height: 30vh;
		overflow-y: auto;
		margin: 0;
		padding: var(--px);
		list-style: none;
	}

	li button {
		width: calc(100% - 2 * var(--px));
		justify-content: space-between;
		/* nomes de skill são conteúdo: fonte de texto, como no workflow */
		font-family: var(--font-body);
		letter-spacing: normal;
	}

	li button[aria-pressed='true'] {
		--frame: var(--color-accent);
	}

	article {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		border-top: var(--px) solid var(--color-border);
	}

	footer {
		display: flex;
		justify-content: flex-end;
	}
</style>
