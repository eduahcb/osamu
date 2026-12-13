<script lang="ts">
	import { untrack } from 'svelte';
	import type { CardChanges } from '#lib/api/cards.ts';
	import type { Card, Repository, Run } from '#lib/types.ts';
	import RunBadge from './run-badge.svelte';
	import RunLog from './run-log.svelte';

	interface Props {
		card: Card;
		run: Run | undefined;
		oncancel: (runId: number) => Promise<void>;
		repositories: Repository[];
		onclose: () => void;
		onsave: (changes: CardChanges) => Promise<void>;
		ondelete: () => Promise<void>;
	}

	let { card, run, oncancel, repositories, onclose, onsave, ondelete }: Props = $props();

	// O formulário começa com os valores do card e depois segue o que você digita.
	let title = $state(untrack(() => card.title));
	let description = $state(untrack(() => card.description));
	let repositoryId = $state(untrack(() => card.repository_id));

	// Com o agente trabalhando, o server recusa mudanças no card.
	let busy = $derived(run?.status === 'queued' || run?.status === 'running');

	// showModal() dá foco preso e fechamento com Esc sem código extra.
	function open(dialog: HTMLDialogElement) {
		dialog.showModal();
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		await onsave({ title, description, repository_id: repositoryId });
		onclose();
	}

	async function remove() {
		await ondelete();
		onclose();
	}
</script>

<dialog class="modal" {@attach open} {onclose} aria-label="Card #{card.id}">
	<form onsubmit={save}>
		<h2>Card #{card.id}</h2>
		<label>Title <input bind:value={title} /></label>
		<label>
			Repository
			<select bind:value={repositoryId}>
				{#each repositories as repository (repository.id)}
					<option value={repository.id}>{repository.name}</option>
				{/each}
			</select>
		</label>
		<label>Description <textarea bind:value={description} rows="8"></textarea></label>
		<div class="actions">
			<button type="button" class="danger" disabled={busy} onclick={remove}>Delete</button>
			<button type="button" onclick={onclose}>Close</button>
			<button class="primary" disabled={busy}>Save</button>
		</div>
	</form>

	{#if run}
		<section aria-label="Agent run">
			<div class="run-heading">
				<h3>Agent run</h3>
				<RunBadge status={run.status} />
				{#if busy}
					<button type="button" onclick={() => oncancel(run.id)}>Cancel run</button>
				{/if}
			</div>
			{#if run.context.agent}
				{@const used = [run.context.agent, ...(run.context.skills ?? [])]}
				<p>Agent {used.map((item) => `${item.name} v${item.version}`).join(' · ')}</p>
			{/if}
			{#if run.commit_hash}
				<p>Commit <code>{run.commit_hash}</code> on branch <code>osamu/card-{card.id}</code></p>
			{/if}
			{#if run.error}<p class="error">{run.error}</p>{/if}
			{#key run.id}
				<RunLog runId={run.id} />
			{/key}
		</section>
	{/if}
</dialog>

<style>
	section {
		display: grid;
		gap: var(--space-2);
		margin-top: var(--space-4);
		border-top: 1px solid var(--color-border);
	}

	.run-heading {
		display: flex;
		align-items: center;
		gap: var(--space-3);
	}

	h3 {
		font-size: var(--font-size-2);
	}

	p {
		margin: 0;
		overflow-wrap: anywhere;
	}
</style>
