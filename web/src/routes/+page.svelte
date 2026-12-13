<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { createBoard } from '#lib/api/boards.ts';
	import { listQuery } from '#lib/list-query.ts';
	import NewBoardDialog from '#lib/components/board/new-board-dialog.svelte';
	import type { Board } from '#lib/types.ts';
	import DataTable from '#lib/components/data-table.svelte';
	import Icon from '#lib/components/icon.svelte';
	import Pagination from '#lib/components/pagination.svelte';
	import SearchFilter from '#lib/components/search-filter.svelte';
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
	let pages = $derived(Math.ceil(data.boards.total / data.boards.page_size));

	async function create(name: string) {
		const board = await createBoard(name);
		await goto(resolve('/boards/[id]', { id: String(board.id) }));
	}
</script>

<main class="page">
	<header>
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
		<!-- A linha de filtros: os próximos entram ao lado da busca. -->
		<div class="filters">
			<SearchFilter label="Search boards" q={data.q} address={(q: string) => address(q, 1)} />
		</div>

		{#if data.boards.items.length > 0}
			<DataTable caption="Boards" columns={['Name', 'Created']} items={data.boards.items}>
				{#snippet row(board: Board)}
					<td><a href={resolve('/boards/[id]', { id: String(board.id) })}>{board.name}</a></td>
					<td>
						<time datetime={board.created_at}>{date.format(new Date(board.created_at))}</time>
					</td>
				{/snippet}
			</DataTable>
		{:else if data.boards.total === 0}
			<p role="status">No board matches “{data.q}”.</p>
		{:else}
			<p role="status">
				Nothing on this page.
				<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- address() usa resolve -->
				<a href={address(data.q, 1)}>Go to the first one</a>
			</p>
		{/if}

		<Pagination page={data.boards.page} {pages} href={(n: number) => address(data.q, n)} />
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

	header {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-4);
		margin-bottom: var(--space-4);
	}

	.filters {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-3);
		margin-bottom: var(--space-8);
	}

	.steps {
		max-width: 46rem;
	}
</style>
