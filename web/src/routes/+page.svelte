<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { createBoard } from '#lib/api/boards.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let name = $state('');
	let error = $state('');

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
	<h1>Boards</h1>

	<ul class="list">
		{#each data.boards as board (board.id)}
			<li><a href={resolve('/boards/[id]', { id: String(board.id) })}>{board.name}</a></li>
		{:else}
			<li>No boards yet.</li>
		{/each}
	</ul>

	<form class="stack" onsubmit={create}>
		<h2>New board</h2>
		<label>Name <input bind:value={name} /></label>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<button class="primary">Create board</button>
	</form>
</main>
