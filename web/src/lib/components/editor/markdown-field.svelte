<!-- Markdown que se lê como página e se edita como texto. -->
<script lang="ts">
	import { untrack } from 'svelte';
	import Icon from '#lib/components/icon.svelte';
	import Markdown from '#lib/components/markdown.svelte';

	interface Props {
		label: string;
		value: string;
		/** Texto que não é markdown, como um script: o preview mostra como está. */
		plain?: boolean;
		/** Um bloco que é um arquivo tem nome, editado junto com o texto. */
		name?: string;
		/** Abre e fecha; começa fechado, a não ser que esteja vazio. */
		collapsible?: boolean;
		/** Se dado, o bloco tem o botão de remover. */
		onremove?: () => void;
	}

	let {
		label,
		value = $bindable(),
		plain = false,
		name = $bindable(),
		collapsible = false,
		onremove
	}: Props = $props();

	// Vazio não tem o que mostrar: abre editando.
	let editing = $state(untrack(() => value.trim() === ''));
	let open = $state(untrack(() => !collapsible || value.trim() === ''));
	// O que "Cancel" devolve. Cada tecla já vai para o rascunho, então "Save" nunca perde nada.
	let before = untrack(() => ({ value, name }));
	// Só rouba o foco quando foi você que pediu para editar.
	let asked = false;

	function edit() {
		before = { value, name };
		asked = true;
		open = true;
		editing = true;
	}

	function focus(area: HTMLTextAreaElement) {
		if (asked) area.focus();
	}

	function cancel() {
		({ value, name } = before);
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
		{#if collapsible}
			<button type="button" class="icon title" aria-expanded={open} onclick={() => (open = !open)}>
				<span class="chevron" class:open><Icon name="arrow-right" /></span>{label}
			</button>
		{:else}
			<span class="title">{label}</span>
		{/if}
		{#if editing}
			<button type="button" onclick={cancel} aria-label="Cancel editing {label}">Cancel</button>
			<button type="button" onclick={() => (editing = false)} aria-label="Done editing {label}">
				Done
			</button>
		{:else}
			<button type="button" onclick={edit} aria-label="Edit {label}">Edit</button>
		{/if}
		{#if onremove}
			<button type="button" class="danger" onclick={onremove} aria-label="Remove {label}">
				<Icon name="trash" />
			</button>
		{/if}
	</header>

	{#if !open}
		<!-- fechado: só o cabeçalho -->
	{:else if editing}
		{#if name !== undefined}
			<input
				class="name"
				bind:value={name}
				aria-label="File name"
				placeholder="references/guide.md"
			/>
		{/if}
		<textarea bind:value aria-label="{label} text" onkeydown={keydown} {@attach focus}></textarea>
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

	/* fechado, não há o que separar */
	header:last-child {
		border-bottom: 0;
	}

	.title {
		flex: 1;
		justify-content: flex-start;
		min-width: 0;
		overflow-wrap: anywhere;
		font-family: var(--font-body);
		font-weight: 700;
		text-align: left;
	}

	.chevron {
		display: inline-flex;
	}

	.chevron.open {
		transform: rotate(90deg);
	}

	.name {
		border-width: 0 0 2px;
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
