<script lang="ts">
	import { untrack } from 'svelte';
	import * as artifactsApi from '#lib/api/artifacts.ts';
	import * as cardsApi from '#lib/api/cards.ts';
	import type { CardChanges } from '#lib/api/cards.ts';
	import * as runsApi from '#lib/api/runs.ts';
	import type { Artifact, Card, Repository, Run } from '#lib/types.ts';
	import ArtifactView from './artifact-view.svelte';
	import PullRequest from './pull-request.svelte';
	import ReviewBar from './review-bar.svelte';
	import RunBadge from './run-badge.svelte';
	import RunLog from './run-log.svelte';

	interface Props {
		card: Card;
		run: Run | undefined;
		/** Lido do quadro, para aparecer assim que o PR for aberto. */
		prUrl: string;
		repositories: Repository[];
		onclose: () => void;
		onsave: (changes: CardChanges) => Promise<void>;
		ondelete: () => Promise<void>;
		/** Algo mudou no server: recarregar o quadro. */
		onchanged: () => Promise<void>;
	}

	let { card, run, prUrl, repositories, onclose, onsave, ondelete, onchanged }: Props = $props();

	// O formulário começa com os valores do card e depois segue o que você digita.
	let title = $state(untrack(() => card.title));
	let description = $state(untrack(() => card.description));
	let repositoryId = $state(untrack(() => card.repository_id));

	// Com o agente trabalhando, o server recusa mudanças no card.
	let busy = $derived(run?.status === 'queued' || run?.status === 'running');
	let pending = $derived(run?.review === 'pending');

	let artifacts = $state<Artifact[]>([]);
	// Há o que publicar se alguma execução do card gerou commit.
	let committed = $state(false);
	let error = $state('');

	// Recarrega os documentos quando a execução muda de estado.
	let version = $derived(`${run?.id}:${run?.status}`);
	$effect(() => {
		void version;
		void reload();
	});

	// Sem escolha sua, abre no documento mais recente se ele espera aprovação.
	let chosen = $state<string>();
	let latest = $derived(artifacts.toSorted((a, b) => b.id - a.id)[0]);
	let tab = $derived(chosen ?? (pending && latest ? latest.name : 'Details'));
	let tabs = $derived([
		'Details',
		...artifacts.map((a) => a.name),
		...(run ? ['Log'] : []),
		...(committed ? ['Pull request'] : [])
	]);
	let current = $derived(artifacts.find((a) => a.name === tab));

	async function reload() {
		try {
			const [documents, runs] = await Promise.all([
				artifactsApi.listArtifacts(card.id),
				runsApi.listRuns(card.id)
			]);
			artifacts = documents;
			committed = runs.some((r) => r.commit_hash !== '');
		} catch (cause) {
			report(cause);
		}
	}

	function report(cause: unknown) {
		error = cause instanceof Error ? cause.message : String(cause);
	}

	async function act(action: () => Promise<unknown>) {
		error = '';
		try {
			await action();
		} catch (cause) {
			report(cause);
		}
		await Promise.all([reload(), onchanged()]);
	}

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
	<header>
		<h2>Card #{card.id}</h2>
		{#if run}<RunBadge {run} />{/if}
		{#if run && busy}
			<button type="button" onclick={() => act(() => runsApi.cancelRun(run.id))}>Cancel run</button>
		{/if}
		<button type="button" onclick={onclose}>Close</button>
	</header>

	{#if error}<p class="error" role="alert">{error}</p>{/if}

	{#if run && pending}
		{#key run.id}
			<ReviewBar
				onapprove={() => act(() => runsApi.approveRun(run.id))}
				onreject={(comment: string) => act(() => runsApi.requestChanges(run.id, comment))}
			/>
		{/key}
	{/if}

	<div class="tabs" role="tablist">
		{#each tabs as name (name)}
			<button type="button" role="tab" aria-selected={tab === name} onclick={() => (chosen = name)}>
				{name}
			</button>
		{/each}
	</div>

	{#if current}
		{@const artifact = current}
		{#key artifact.id}
			<ArtifactView
				{artifact}
				disabled={busy}
				onsave={(content: string) => {
					chosen = artifact.name; // continua nesta aba depois de salvar
					return act(() => artifactsApi.saveArtifact(card.id, artifact.name, content));
				}}
			/>
		{/key}
	{:else if tab === 'Pull request'}
		<PullRequest
			branch="osamu/card-{card.id}"
			url={prUrl}
			{run}
			onpublish={() => act(() => cardsApi.publishCard(card.id))}
		/>
	{:else if tab === 'Log' && run}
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
	{:else}
		<form onsubmit={save}>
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
				<button class="primary" disabled={busy}>Save</button>
			</div>
		</form>
	{/if}
</dialog>

<style>
	header {
		display: flex;
		align-items: center;
		gap: var(--space-3);
	}

	h2 {
		margin-right: auto;
	}

	.tabs {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1);
		margin: var(--space-3) 0;
		border-bottom: 1px solid var(--color-border);
	}

	.tabs button {
		border-color: transparent;
		border-bottom-width: 2px;
		border-radius: 0;
		background: transparent;
	}

	.tabs button[aria-selected='true'] {
		border-bottom-color: var(--color-accent);
		font-weight: 600;
	}

	p {
		overflow-wrap: anywhere;
	}
</style>
