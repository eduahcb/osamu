<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { createBoard } from '#lib/api/boards.ts';
	import { listQuery } from '#lib/list-query.ts';
	import NewBoardDialog from '#lib/components/board/new-board-dialog.svelte';
	import type { Board } from '#lib/types.ts';
	import Icon from '#lib/components/icon.svelte';
	import PagedList from '#lib/components/paged-list.svelte';
	import Snackbar from '#lib/components/snackbar.svelte';
	import { dismissed } from '#lib/dismissed.ts';
	import SetupSteps from '#lib/components/setup-steps.svelte';
	import { nextWarning, setupSteps } from '#lib/setup.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let creating = $state(false);
	let steps = $derived(
		setupSteps({
			repository: data.repositories.length,
			skill: data.skills.length,
			agent: data.agents.length,
			board: data.hasBoards ? 1 : 0
		})
	);

	// Com quadros, o que ainda falta vira um aviso; sem quadros, os passos já dizem.
	let warning = $derived(
		data.hasBoards
			? nextWarning(
					{
						repository: data.repositories.length,
						agent: data.agents.length,
						skill: data.skills.length
					},
					dismissed
				)
			: undefined
	);

	const date = new Intl.DateTimeFormat('en', { dateStyle: 'medium' });
	const address = (q: string, page: number) => resolve('/') + listQuery(q, page);

	async function create(name: string) {
		const board = await createBoard(name);
		await goto(resolve('/boards/[id]', { id: String(board.id) }));
	}
</script>

<main class="page">
	<header class="list-header">
		<h1>{data.hasBoards ? 'Boards' : 'Set up your factory'}</h1>
		<button class="primary" onclick={() => (creating = true)}>
			<Icon name="plus" />New board
		</button>
	</header>

	{#if !data.hasBoards}
		<p>Four steps until an agent can work on your first card.</p>
		<div class="steps"><SetupSteps {steps} oncreate={() => (creating = true)} /></div>
	{/if}

	{#if data.hasBoards}
		<PagedList
			caption="Boards"
			noun="board"
			columns={['Name', 'Created']}
			list={data.boards}
			q={data.q}
			{address}
		>
			{#snippet row(board: Board)}
				<td><a href={resolve('/boards/[id]', { id: String(board.id) })}>{board.name}</a></td>
				<td><time datetime={board.created_at}>{date.format(new Date(board.created_at))}</time></td>
			{/snippet}
		</PagedList>
	{/if}
</main>

<Snackbar message={warning?.message} ondismiss={() => warning && dismissed.add(warning.id)}>
	{#snippet action()}
		{#if warning}<a href={resolve(warning.path)}>{warning.action}</a>{/if}
	{/snippet}
</Snackbar>

{#if creating}
	<NewBoardDialog onclose={() => (creating = false)} oncreate={create} />
{/if}

<style>
	/* a snackbar não cobre a paginação */
	main {
		padding-bottom: 8rem;
	}

	.steps {
		max-width: 46rem;
	}
</style>
