<!-- Markdown que se lê como página e se edita como texto. -->
<script lang="ts">
	import { untrack } from 'svelte';
	import Markdown from '#lib/components/markdown.svelte';

	interface Props {
		label: string;
		value: string;
		/** Texto que não é markdown, como um script: o preview mostra como está. */
		plain?: boolean;
	}

	let { label, value = $bindable(), plain = false }: Props = $props();

	// Vazio não tem o que mostrar: abre editando.
	let editing = $state(untrack(() => value.trim() === ''));
	// O que "Cancel" devolve. Cada tecla já vai para o rascunho, então "Save" nunca perde nada.
	let before = untrack(() => value);
	// Só rouba o foco quando foi você que pediu para editar.
	let asked = false;

	function edit() {
		before = value;
		asked = true;
		editing = true;
	}

	function focus(area: HTMLTextAreaElement) {
		if (asked) area.focus();
	}

	function cancel() {
		value = before;
		editing = false;
	}

	function keydown(event: KeyboardEvent) {
		if (event.key !== 'Escape') return;
		event.preventDefault();
		cancel();
	}
</script>

<section class="frame" aria-label={label}>
	<header>
		<span class="display">{label}</span>
		{#if editing}
			<button type="button" onclick={cancel} aria-label="Cancel editing {label}">Cancel</button>
			<button type="button" onclick={() => (editing = false)} aria-label="Done editing {label}">
				Done
			</button>
		{:else}
			<button type="button" onclick={edit} aria-label="Edit {label}">Edit</button>
		{/if}
	</header>

	{#if editing}
		<textarea bind:value aria-label={label} onkeydown={keydown} {@attach focus}></textarea>
	{:else}
		<!-- Duplo clique é o atalho; pelo teclado, o botão Edit. -->
		<div class="preview" role="presentation" ondblclick={edit}>
			{#if value.trim() === ''}
				<p class="empty">Nothing yet. Double-click to write.</p>
			{:else if plain}
				<pre>{value}</pre>
			{:else}
				<Markdown source={value} />
			{/if}
		</div>
	{/if}
</section>

<style>
	section {
		margin: var(--px);
	}

	header {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		padding: var(--space-2) var(--space-3);
		border-bottom: var(--px) solid var(--color-border);
	}

	header span {
		flex: 1;
		font-weight: 700;
	}

	textarea {
		display: block;
		min-height: 18rem;
		field-sizing: content;
		resize: vertical;
		border: 0;
		font-family: var(--font-label);
		font-size: var(--font-size-1);
	}

	.preview {
		min-height: 8rem;
		max-width: 80ch;
		padding: var(--space-2) var(--space-4);
	}

	pre {
		overflow-x: auto;
		white-space: pre-wrap;
	}

	.empty {
		color: var(--color-text-muted);
	}
</style>
