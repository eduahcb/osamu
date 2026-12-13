<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import * as v from 'valibot';
	import { createProject, ProjectInputSchema } from '#lib/api/projects.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let name = $state('');
	let repoPath = $state('');
	let error = $state('');

	async function create(event: SubmitEvent) {
		event.preventDefault();
		const input = v.safeParse(ProjectInputSchema, { name, repo_path: repoPath });
		if (!input.success) {
			error = input.issues[0].message;
			return;
		}
		try {
			const project = await createProject(input.output);
			await goto(resolve('/projects/[id]', { id: String(project.id) }));
		} catch (cause) {
			error = cause instanceof Error ? cause.message : String(cause);
		}
	}
</script>

<main>
	<h1>Projects</h1>

	<ul>
		{#each data.projects as project (project.id)}
			<li>
				<a href={resolve('/projects/[id]', { id: String(project.id) })}>{project.name}</a>
				<span>{project.repo_path}</span>
			</li>
		{:else}
			<li>No projects yet.</li>
		{/each}
	</ul>

	<form onsubmit={create} novalidate>
		<h2>New project</h2>
		<label>Name <input bind:value={name} /></label>
		<label>Repository path <input bind:value={repoPath} placeholder="/path/to/repo" /></label>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<button class="primary">Create project</button>
	</form>
</main>

<style>
	main {
		max-width: 40rem;
		margin: 0 auto;
		padding: var(--space-6);
	}

	ul {
		padding: 0;
		list-style: none;
	}

	li {
		display: flex;
		justify-content: space-between;
		gap: var(--space-3);
		padding: var(--space-2) 0;
		border-bottom: 1px solid var(--color-border);
	}

	span {
		color: var(--color-text-muted);
		font-size: var(--font-size-1);
	}

	form {
		display: grid;
		gap: var(--space-3);
		margin-top: var(--space-6);
	}
</style>
