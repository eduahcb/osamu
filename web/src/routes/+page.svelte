<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { createBoard } from '#lib/api/boards.ts';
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
			board: data.boards.length
		})
	);
	let ready = $derived(setupDone(steps));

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

	{#if data.boards.length > 0}
		{#if !ready}<h2>Boards</h2>{/if}
		<ul class="list">
			{#each data.boards as board (board.id)}
				<li><a href={resolve('/boards/[id]', { id: String(board.id) })}>{board.name}</a></li>
			{/each}
		</ul>
	{/if}

	<form class="stack" onsubmit={create}>
		<h2>New board</h2>
		<label>Name <input bind:value={name} /></label>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<button class="primary">Create board</button>
	</form>
</main>
