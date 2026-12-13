<script lang="ts">
	import { invalidate } from '$app/navigation';
	import * as v from 'valibot';
	import {
		createRepository,
		deleteRepository,
		RepositoryInputSchema
	} from '#lib/api/repositories.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let name = $state('');
	let path = $state('');
	let error = $state('');

	async function change(action: () => Promise<unknown>) {
		error = '';
		try {
			await action();
		} catch (cause) {
			error = cause instanceof Error ? cause.message : String(cause);
		}
		await invalidate('app:repositories');
	}

	async function create(event: SubmitEvent) {
		event.preventDefault();
		const input = v.safeParse(RepositoryInputSchema, { name, path });
		if (!input.success) {
			error = input.issues[0].message;
			return;
		}
		await change(async () => {
			await createRepository(input.output);
			name = '';
			path = '';
		});
	}
</script>

<main class="page">
	<h1>Repositories</h1>

	<ul class="list">
		{#each data.repositories as repository (repository.id)}
			<li class="frame">
				<strong>{repository.name}</strong>
				<span>{repository.path}</span>
				<button
					class="danger"
					onclick={() => change(() => deleteRepository(repository.id))}
					aria-label="Remove {repository.name}"
				>
					Remove
				</button>
			</li>
		{:else}
			<li>No repositories yet.</li>
		{/each}
	</ul>

	<form class="stack" onsubmit={create} novalidate>
		<h2>Add repository</h2>
		<label>Name <input bind:value={name} placeholder="backend" /></label>
		<label>Path <input bind:value={path} placeholder="/path/to/repo" /></label>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<button class="primary">Add repository</button>
	</form>
</main>
