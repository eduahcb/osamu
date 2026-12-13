<script lang="ts">
	import { afterNavigate, goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { createBoard } from '#lib/api/boards.ts';
	import { boardQuery } from '#lib/board-query.ts';
	import type { Board } from '#lib/types.ts';
	import DataTable from '#lib/components/data-table.svelte';
	import Pagination from '#lib/components/pagination.svelte';
	import SetupSteps from '#lib/components/setup-steps.svelte';
	import { setupDone, setupSteps } from '#lib/setup.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let name = $state('');
	let error = $state('');
	let steps = $derived(
		setupSteps({
			repository: data.repositories.length,
			skill: data.skills.length,
			agent: data.agents.length,
			board: data.hasBoards ? 1 : 0
		})
	);
	let ready = $derived(setupDone(steps));

	const date = new Intl.DateTimeFormat('en', { dateStyle: 'medium' });
	const address = (q: string, page: number) => resolve('/') + boardQuery(q, page);
	let pages = $derived(Math.ceil(data.boards.total / data.boards.page_size));

	// O campo segue o que você digita; só a navegação de fora (voltar, menu) o troca.
	let term = $state('');
	afterNavigate(({ type }) => {
		if (type !== 'goto') term = data.q;
	});

	let waiting: ReturnType<typeof setTimeout> | undefined;
	$effect(() => () => clearTimeout(waiting));

	function search(delay: number) {
		clearTimeout(waiting);
		waiting = setTimeout(() => {
			// eslint-disable-next-line svelte/no-navigation-without-resolve -- address() usa resolve
			void goto(address(term.trim(), 1), { replace: true, reset: false });
		}, delay);
	}

	async function create(event: SubmitEvent) {
		event.preventDefault();
		try {
			const board = await createBoard(name);
			await goto(resolve('/boards/[id]', { id: String(board.id) }));
		} catch (cause) {
			error = cause instanceof Error ? cause.message : String(cause);
		}
	}
</script>

<main class="page">
	<h1>{ready ? 'Boards' : 'Set up your factory'}</h1>

	{#if !ready}
		<p>Four steps until an agent can work on your first card.</p>
		<SetupSteps {steps} />
	{/if}

	{#if data.hasBoards}
		{#if !ready}<h2>Boards</h2>{/if}
		<form
			role="search"
			onsubmit={(event) => {
				event.preventDefault();
				search(0);
			}}
		>
			<input
				type="search"
				placeholder="Search boards"
				aria-label="Search boards"
				bind:value={term}
				oninput={() => search(250)}
			/>
		</form>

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

	<form class="stack" onsubmit={create}>
		<h2>New board</h2>
		<label>Name <input bind:value={name} /></label>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<button class="primary">Create board</button>
	</form>
</main>
