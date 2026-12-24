<script lang="ts">
	import { untrack } from 'svelte';
	import * as artifactsApi from '#lib/api/artifacts.ts';
	import * as cardsApi from '#lib/api/cards.ts';
	import type { CardChanges } from '#lib/api/cards.ts';
	import * as runsApi from '#lib/api/runs.ts';
	import ConfirmDialog from '#lib/components/confirm-dialog.svelte';
	import MarkdownField from '#lib/components/editor/markdown-field.svelte';
	import UnsavedGuard from '#lib/components/editor/unsaved-guard.svelte';
	import { formatChoice } from '#lib/combobox.ts';
	import Icon from '#lib/components/icon.svelte';
	import { detailedTokens, totalUsage } from '#lib/token-usage.ts';
	import type { Artifact, Card, Project, Run } from '#lib/types.ts';
	import ArtifactView from './artifact-view.svelte';
	import CardMenu from './card-menu.svelte';
	import PullRequest from './pull-request.svelte';
	import ReviewBar from './review-bar.svelte';
	import RunBadge from './run-badge.svelte';
	import RunLog from './run-log.svelte';

	interface Props {
		card: Card;
		run: Run | undefined;
		/** Lido do quadro, para aparecer assim que o PR for aberto. */
		prUrl: string;
		projects: Project[];
		/** Onde o card está e para onde a aprovação o leva. */
		column: string;
		next: string | undefined;
		onclose: () => void;
		onsave: (changes: CardChanges) => Promise<void>;
		ondelete: () => Promise<void>;
		/** Algo mudou no server: recarregar o quadro. */
		onchanged: () => Promise<void>;
	}

	let { card, run, prUrl, projects, column, next, onclose, onsave, ondelete, onchanged }: Props =
		$props();

	// O formulário começa com os valores do card e depois segue o que você digita.
	let title = $state(untrack(() => card.title));
	let description = $state(untrack(() => card.description));
	let projectId = $state(untrack(() => card.project_id));

	// Com o agente trabalhando, o server recusa mudanças no card.
	let busy = $derived(run?.status === 'queued' || run?.status === 'running');
	let pending = $derived(run?.review === 'pending');

	// O que já está gravado: depois de salvar, não há o que perder.
	let saved = $state(
		untrack(() => ({
			title: card.title,
			description: card.description,
			project_id: card.project_id
		}))
	);
	const dirty = () =>
		title !== saved.title || description !== saved.description || projectId !== saved.project_id;
	let discarding = $state(false);
	let deleting = $state(false);

	let artifacts = $state<Artifact[]>([]);
	let history = $state<Run[]>([]);
	let spent = $derived(totalUsage(history));
	// Há o que publicar se alguma execução do card gerou commit.
	let committed = $state(false);
	let error = $state('');
	let project = $derived(projects.find((r) => r.id === card.project_id)?.name);

	// Recarrega quando a execução muda de estado ou gasta mais.
	let version = $derived(`${run?.id}:${run?.status}:${run?.tokens}`);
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
			history = runs;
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

	function close() {
		if (dirty()) discarding = true;
		else onclose();
	}

	// O Esc do próprio <dialog> fecharia sem perguntar. Quem está por dentro trata o seu antes.
	function keydown(event: KeyboardEvent) {
		if (event.key !== 'Escape' || event.defaultPrevented) return;
		event.preventDefault();
		close();
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		const changes = { title, description, project_id: projectId };
		await onsave(changes);
		saved = changes;
		onclose();
	}

	async function remove() {
		await ondelete();
		saved = { title, description, project_id: projectId };
		onclose();
	}
</script>

<dialog
	class="modal card"
	{@attach open}
	oncancel={(event) => event.preventDefault()}
	onkeydown={keydown}
	aria-label="Card #{card.id}"
>
	<header>
		<div class="heading">
			<h2>{card.title}</h2>
			<p class="meta">
				<span class="code">#{card.id}</span>
				<span>{project}</span>
				<span>{column}</span>
				<span>branch osamu/card-{card.id}</span>
				{#if run}<RunBadge {run} />{/if}
				{#if spent.tokens > 0}<span>{detailedTokens(spent)}</span>{/if}
			</p>
		</div>
		{#if run && busy}
			<button type="button" onclick={() => act(() => runsApi.cancelRun(run.id))}>Cancel run</button>
		{/if}
		<CardMenu {busy} ondelete={() => (deleting = true)} />
		<button type="button" class="icon" aria-label="Close" onclick={close}>
			<Icon name="close" size={24} />
		</button>
	</header>

	<div class="tabs" role="tablist">
		{#each tabs as name (name)}
			<button type="button" role="tab" aria-selected={tab === name} onclick={() => (chosen = name)}>
				{name}
			</button>
		{/each}
	</div>

	<div class="body">
		{#if error}<p class="error" role="alert">{error}</p>{/if}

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
			{#if run.context.model}
				<p>
					Model <code>{formatChoice({ provider: run.provider, model: run.context.model })}</code>
				</p>
			{/if}
			{#if run.commit_hash}
				<p>Commit <code>{run.commit_hash}</code> on branch <code>osamu/card-{card.id}</code></p>
			{/if}
			{#if run.error}<p class="error">{run.error}</p>{/if}
			{#if spent.tokens > 0}
				<ul class="usage" aria-label="Tokens by run">
					{#each history as item (item.id)}
						<li>Run #{item.id} · {item.status} · {detailedTokens(item)}</li>
					{/each}
				</ul>
			{/if}
			{#key run.id}
				<RunLog runId={run.id} />
			{/key}
		{:else}
			<form onsubmit={save}>
				<label>Title <input bind:value={title} /></label>
				<label>
					Project
					<select bind:value={projectId}>
						{#each projects as project (project.id)}
							<option value={project.id}>{project.name}</option>
						{/each}
					</select>
				</label>
				<MarkdownField label="Description" bind:value={description} />
				<div class="actions">
					<button type="button" onclick={close}>Cancel</button>
					<button class="primary" disabled={busy}>Save</button>
				</div>
			</form>
		{/if}
	</div>

	{#if run && pending}
		{#key run.id}
			<ReviewBar
				{next}
				onapprove={() => act(() => runsApi.approveRun(run.id))}
				onreject={(comment: string) => act(() => runsApi.requestChanges(run.id, comment))}
			/>
		{/key}
	{/if}
</dialog>

<UnsavedGuard {dirty} />

{#if discarding}
	<ConfirmDialog
		title="Discard changes?"
		message="What you wrote here has not been saved."
		action="Discard"
		onclose={() => (discarding = false)}
		onconfirm={() => Promise.resolve(onclose())}
	/>
{/if}

{#if deleting}
	<ConfirmDialog
		title="Delete card?"
		message="The card, its documents and its history will be deleted. The branch and the pull request are not touched."
		action="Delete"
		onclose={() => (deleting = false)}
		onconfirm={remove}
	/>
{/if}

<style>
	.card {
		width: min(56rem, 94vw);
		height: min(44rem, 90vh);
		padding: 0;
	}

	/* só quando aberto: display em um dialog fechado o mostraria */
	.card[open] {
		display: flex;
		flex-direction: column;
	}

	header {
		display: flex;
		align-items: start;
		gap: var(--space-3);
		padding: var(--space-4) var(--space-6) 0;
	}

	.heading {
		flex: 1;
		min-width: 0;
	}

	h2 {
		overflow-wrap: anywhere;
	}

	.meta {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-1) var(--space-4);
		margin: var(--space-1) 0 0;
		color: var(--color-text-muted);
		font-size: var(--font-size-1);
	}

	.tabs {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1);
		padding: var(--space-4) var(--space-6) 0;
		border-bottom: var(--px) solid var(--color-border);
	}

	.tabs button {
		--frame: transparent;
		margin: 0;
		background: transparent;
		color: var(--color-text-muted);
		font-weight: 500;
	}

	.tabs button[aria-selected='true'] {
		background: var(--color-accent);
		color: var(--color-on-accent);
	}

	.body {
		flex: 1;
		min-height: 0;
		overflow: auto;
		padding: var(--space-4) var(--space-6);
		background: var(--color-bg);
	}

	.usage {
		margin: 0 0 var(--space-3);
		padding: 0;
		list-style: none;
		color: var(--color-text-muted);
		font-size: var(--font-size-1);
		font-variant-numeric: tabular-nums;
	}

	.actions {
		justify-content: flex-end;
	}

	/* mais baixo que nas telas de edição, para Cancel e Save ficarem à vista */
	.body :global(textarea) {
		min-height: 10rem;
	}

	.body p {
		overflow-wrap: anywhere;
	}
</style>
