<!-- Um card novo: o que fazer à esquerda, onde ele entra à direita. -->
<script lang="ts">
	import { untrack } from 'svelte';
	import ConfirmDialog from '#lib/components/confirm-dialog.svelte';
	import MarkdownField from '#lib/components/editor/markdown-field.svelte';
	import UnsavedGuard from '#lib/components/editor/unsaved-guard.svelte';
	import Icon from '#lib/components/icon.svelte';
	import type { Agent, Column, Repository } from '#lib/types.ts';

	export interface NewCard {
		columnId: number;
		title: string;
		description: string;
		repositoryId: number;
	}

	interface Props {
		columns: Column[];
		repositories: Repository[];
		agents: Agent[];
		/** A coluna de onde você pediu o card. */
		columnId: number;
		onclose: () => void;
		/** Rejeita se o server recusar; a modal continua aberta e mostra o motivo. */
		oncreate: (card: NewCard) => Promise<void>;
	}

	let { columns, repositories, agents, columnId, onclose, oncreate }: Props = $props();

	let title = $state('');
	let description = $state('');
	let column = $state(untrack(() => columnId));
	let repositoryId = $state(untrack(() => repositories[0]?.id));
	let saving = $state(false);
	let discarding = $state(false);
	let error = $state('');

	// Quem começa a trabalhar assim que o card entrar, se a coluna tiver agente.
	let agent = $derived(agents.find((a) => a.id === columns.find((c) => c.id === column)?.agent_id));
	const dirty = () => !saving && (title.trim() !== '' || description.trim() !== '');

	function open(dialog: HTMLDialogElement) {
		dialog.showModal();
	}

	function close() {
		if (dirty()) discarding = true;
		else onclose();
	}

	// O Esc do próprio <dialog> fecharia sem perguntar. O campo de descrição trata o dele antes.
	function keydown(event: KeyboardEvent) {
		if (event.key !== 'Escape' || event.defaultPrevented) return;
		event.preventDefault();
		close();
	}

	async function create(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		saving = true;
		try {
			await oncreate({ columnId: column, title, description, repositoryId });
			onclose();
		} catch (cause) {
			error = cause instanceof Error ? cause.message : String(cause);
			saving = false;
		}
	}
</script>

<dialog
	class="modal new-card"
	{@attach open}
	oncancel={(event) => event.preventDefault()}
	onkeydown={keydown}
	aria-label="New card"
>
	<form onsubmit={create}>
		<header>
			<h2>New card</h2>
			<button type="button" class="icon" aria-label="Close" onclick={close}>
				<Icon name="close" size={24} />
			</button>
		</header>

		{#if error}<p class="error" role="alert">{error}</p>{/if}

		<label>Title <input bind:value={title} required autofocus /></label>

		<div class="columns">
			<MarkdownField label="Description" bind:value={description} />
			<div class="side">
				<label>
					Column
					<select bind:value={column}>
						{#each columns as item (item.id)}
							<option value={item.id}>{item.name}</option>
						{/each}
					</select>
				</label>
				{#if agent}
					<p class="hint" role="status">{agent.name} starts as soon as you create it.</p>
				{/if}
				<label>
					Repository
					<select bind:value={repositoryId}>
						{#each repositories as repository (repository.id)}
							<option value={repository.id}>{repository.name}</option>
						{/each}
					</select>
				</label>
			</div>
		</div>

		<div class="actions">
			<button type="button" onclick={close}>Cancel</button>
			<button class="primary" disabled={saving}>Create card</button>
		</div>
	</form>
</dialog>

<UnsavedGuard {dirty} />

{#if discarding}
	<ConfirmDialog
		title="Discard this card?"
		message="What you wrote here has not been saved."
		action="Discard"
		onclose={() => (discarding = false)}
		onconfirm={async () => onclose()}
	/>
{/if}

<style>
	.new-card {
		width: min(64rem, 94vw);
	}

	header {
		display: flex;
		align-items: center;
		justify-content: space-between;
	}

	.columns {
		display: flex;
		flex-wrap: wrap;
		align-items: start;
		gap: var(--space-4);
	}

	/* a descrição fica com o espaço; em tela estreita a lateral desce */
	.columns :global(> section) {
		flex: 3 1 24rem;
		min-width: 0;
	}

	.side {
		display: grid;
		flex: 1 1 14rem;
		gap: var(--space-3);
	}

	.hint {
		margin: 0;
		color: var(--color-info);
		font-size: var(--font-size-1);
	}

	.actions {
		justify-content: flex-end;
	}
</style>
