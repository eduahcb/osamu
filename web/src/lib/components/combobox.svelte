<script lang="ts">
	import {
		buildRows,
		initialActive,
		isChosen,
		moveActive,
		optionsOf,
		type Choice,
		type Group
	} from '#lib/combobox.ts';

	interface Action {
		label: string;
		/** Enquanto espera, mostra este texto no lugar do rótulo e não deixa pedir de novo. */
		busyLabel: string;
		busy: boolean;
		disabled: boolean;
		run: () => void;
	}

	interface Props {
		label: string;
		/** O texto do campo. */
		value: string;
		/** O que está escolhido, para marcar e destacar a opção. */
		choice: Choice;
		groups: Group[];
		/** Chamado ao escolher uma opção da lista (digitar não passa por aqui). */
		onpick: (group: string, option: string) => void;
		placeholder?: string;
		disabled?: boolean;
		/** Um último item da lista, discreto, que faz algo em vez de escolher. */
		action?: Action;
	}

	let {
		label,
		value = $bindable(),
		choice,
		groups,
		onpick,
		placeholder = '',
		disabled = false,
		action
	}: Props = $props();

	// Campo de texto com uma lista de sugestões agrupadas: o nome digitado vale, e abrir mostra todas as
	// opções (o <datalist> do navegador só mostra as que contêm o texto, e o valor atual esconde as outras).
	const uid = $props.id();
	const listId = `${uid}-list`;

	let open = $state(false);
	let typed = $state(false);
	let active = $state(-1);
	let input: HTMLInputElement;

	let rows = $derived(buildRows(groups, value, typed));
	let options = $derived(optionsOf(rows));
	// O item de ação vem depois das opções e entra na navegação pelo teclado.
	let count = $derived(options.length + (action ? 1 : 0));

	function show() {
		if (open || disabled) return;
		typed = false;
		open = true;
		active = initialActive(buildRows(groups, value, false), choice);
	}

	function close() {
		open = false;
		active = -1;
	}

	function choose(group: string, option: string) {
		onpick(group, option);
		close();
		input.focus();
	}

	function runAction() {
		if (!action || action.disabled || action.busy) return;
		action.run();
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
				active = moveActive(active, event.key === 'ArrowDown' ? 1 : -1, count);
				break;
			case 'Enter':
				// Com um item em foco, age; sem ele, o Enter segue para o formulário.
				if (open && active >= 0) {
					event.preventDefault();
					if (active < options.length) choose(options[active].group, options[active].option);
					else runAction();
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

	// Mantém o item em foco à vista, quando a lista rola.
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
	{#if open && count > 0}
		<!-- O mousedown não tira o foco do campo; a escolha acontece no clique. -->
		<ul
			id={listId}
			role="listbox"
			aria-label={label}
			onmousedown={(event) => event.preventDefault()}
		>
			{#each rows as row (row.key)}
				{#if row.kind === 'group'}
					<li role="presentation" class="group">
						<span>{row.label}</span>
						{#if row.hint}<small>{row.hint}</small>{/if}
					</li>
				{:else}
					<!-- O foco fica no campo, que trata as teclas (aria-activedescendant). -->
					<!-- svelte-ignore a11y_click_events_have_key_events -->
					<li
						id="{uid}-{row.index}"
						role="option"
						aria-selected={isChosen(row, choice)}
						class:active={row.index === active}
						class:indented={row.group !== ''}
						onclick={() => choose(row.group, row.option)}
					>
						{row.option}
					</li>
				{/if}
			{/each}
			{#if action}
				<!-- svelte-ignore a11y_click_events_have_key_events -->
				<li
					id="{uid}-{options.length}"
					role="option"
					aria-selected="false"
					aria-disabled={action.disabled || action.busy}
					class="action"
					class:active={options.length === active}
					onclick={runAction}
				>
					{action.busy ? action.busyLabel : action.label}
				</li>
			{/if}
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

	li.group {
		display: flex;
		gap: var(--space-2);
		align-items: baseline;
		padding: var(--space-2) var(--space-3) var(--space-1);
		cursor: default;
		font-weight: 700;
		font-size: 0.85em;
	}

	li.group small {
		font-weight: 400;
		opacity: 0.7;
	}

	li.indented {
		padding-left: var(--space-5, 1.5rem);
	}

	li.action {
		border-top: var(--px) solid var(--color-border);
		font-size: 0.85em;
		opacity: 0.75;
	}

	li.action[aria-disabled='true'] {
		cursor: default;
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
