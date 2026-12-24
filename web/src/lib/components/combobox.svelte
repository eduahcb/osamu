<script lang="ts">
	import { initialActive, moveActive, visibleOptions } from '#lib/combobox.ts';

	interface Props {
		label: string;
		value: string;
		options: string[];
		placeholder?: string;
		disabled?: boolean;
	}

	let { label, value = $bindable(), options, placeholder = '', disabled = false }: Props = $props();

	// Campo de texto com uma lista de sugestões: o nome digitado vale, e abrir mostra todas as opções
	// (o <datalist> do navegador só mostra as que contêm o texto, e o valor atual esconde as outras).
	const uid = $props.id();
	const listId = `${uid}-list`;

	let open = $state(false);
	let typed = $state(false);
	let active = $state(-1);
	let input: HTMLInputElement;

	let shown = $derived(visibleOptions(options, value, typed));

	function show() {
		if (open || disabled) return;
		typed = false;
		open = true;
		active = initialActive(visibleOptions(options, value, false), value);
	}

	function close() {
		open = false;
		active = -1;
	}

	function choose(option: string) {
		value = option;
		close();
		input.focus();
	}

	function oninput() {
		typed = true;
		open = true;
		active = -1;
	}

	function onkeydown(event: KeyboardEvent) {
		switch (event.key) {
			case 'ArrowDown':
			case 'ArrowUp':
				event.preventDefault();
				if (!open) {
					show();
					return;
				}
				active = moveActive(active, event.key === 'ArrowDown' ? 1 : -1, shown.length);
				break;
			case 'Enter':
				// Com uma opção em foco, escolhe; sem ela, o Enter segue para o formulário.
				if (open && active >= 0) {
					event.preventDefault();
					choose(shown[active]);
				}
				break;
			case 'Escape':
				// Fecha só a lista; o segundo Escape fecha o diálogo.
				if (open) {
					event.preventDefault();
					event.stopPropagation();
					close();
				}
				break;
			case 'Tab':
				close();
				break;
		}
	}

	// Mantém a opção em foco à vista, quando a lista rola.
	$effect(() => {
		if (open && active >= 0) {
			document.getElementById(`${uid}-${active}`)?.scrollIntoView({ block: 'nearest' });
		}
	});
</script>

<div class="combobox">
	<label for="{uid}-input">{label}</label>
	<input
		id="{uid}-input"
		bind:this={input}
		bind:value
		role="combobox"
		aria-expanded={open}
		aria-controls={listId}
		aria-autocomplete="list"
		aria-activedescendant={open && active >= 0 ? `${uid}-${active}` : undefined}
		autocomplete="off"
		{placeholder}
		{disabled}
		onfocus={show}
		onclick={show}
		onblur={close}
		{oninput}
		{onkeydown}
	/>
	{#if open && shown.length > 0}
		<!-- O mousedown não tira o foco do campo; a escolha acontece no clique. -->
		<ul
			id={listId}
			role="listbox"
			aria-label={label}
			onmousedown={(event) => event.preventDefault()}
		>
			{#each shown as option, index (option)}
				<!-- O foco fica no campo, que trata as teclas (aria-activedescendant). -->
				<!-- svelte-ignore a11y_click_events_have_key_events -->
				<li
					id="{uid}-{index}"
					role="option"
					aria-selected={option === value.trim()}
					class:active={index === active}
					onclick={() => choose(option)}
				>
					{option}
				</li>
			{/each}
		</ul>
	{/if}
</div>

<style>
	.combobox {
		position: relative;
		display: grid;
		gap: var(--space-1);
	}

	ul {
		position: absolute;
		inset: 100% 0 auto;
		z-index: 2;
		max-height: 14rem;
		margin: var(--space-1) 0 0;
		padding: 0;
		overflow-y: auto;
		list-style: none;
		border: var(--px) solid var(--color-border);
		background: var(--color-surface);
	}

	li {
		padding: var(--space-2) var(--space-3);
		cursor: pointer;
		overflow-wrap: anywhere;
	}

	li[aria-selected='true'] {
		color: var(--color-accent);
		font-weight: 700;
	}

	li.active,
	li:hover {
		background: var(--color-accent);
		color: var(--color-on-accent);
	}
</style>
