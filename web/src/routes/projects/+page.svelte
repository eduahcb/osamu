<script lang="ts">
	import { invalidate } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { createProject, deleteProject } from '#lib/api/projects.ts';
	import ConfirmDialog from '#lib/components/confirm-dialog.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
	import Icon from '#lib/components/icon.svelte';
	import PagedList from '#lib/components/paged-list.svelte';
	import NewProjectDialog from '#lib/components/project/new-project-dialog.svelte';
	import { listQuery } from '#lib/list-query.ts';
	import type { Project, ProjectInput } from '#lib/types.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let adding = $state(false);
	let removing = $state<Project>();

	const date = new Intl.DateTimeFormat('en', { dateStyle: 'medium' });
	const address = (q: string, page: number) => resolve('/projects') + listQuery(q, page);

	async function change(action: Promise<unknown>) {
		await action;
		await invalidate('app:projects');
	}
</script>

<main class="page">
	<header class="list-header">
		<h1>Projects</h1>
		{#if data.hasProjects}
			<button class="primary" onclick={() => (adding = true)}>
				<Icon name="plus" />Add project
			</button>
		{/if}
	</header>

	{#if !data.hasProjects}
		<EmptyState
			icon="github"
			title="Start with an integration"
			message="Connect GitHub to pick your projects instead of typing the repository URL."
		>
			<a class="button primary" href={resolve('/integrations')}>Connect GitHub</a>
			<button type="button" class="icon" onclick={() => (adding = true)}>
				Or add a repository URL
			</button>
		</EmptyState>
	{:else}
		<PagedList
			caption="Projects"
			noun="project"
			columns={['Name', 'Repository', 'Added', 'Actions']}
			wide={1}
			list={data.projects}
			q={data.q}
			{address}
		>
			{#snippet row(project: Project)}
				<td><strong>{project.name}</strong></td>
				<td><code>{project.origin}</code></td>
				<td>
					<time datetime={project.created_at}>
						{date.format(new Date(project.created_at))}
					</time>
				</td>
				<td>
					<button
						class="danger"
						aria-label="Remove {project.name}"
						onclick={() => (removing = project)}
					>
						Remove
					</button>
				</td>
			{/snippet}
		</PagedList>
	{/if}
</main>

{#if adding}
	<NewProjectDialog
		onclose={() => (adding = false)}
		oncreate={(input: ProjectInput) => change(createProject(input))}
	/>
{/if}

{#if removing}
	<ConfirmDialog
		title="Remove project"
		message="Osamu forgets “{removing.name}”. Your clone on disk is not touched."
		action="Remove"
		onclose={() => (removing = undefined)}
		onconfirm={() => change(deleteProject(removing!.id))}
	/>
{/if}

<style>
	/* no celular a URL quebra, mas não vira uma coluna de letras: a tabela rola */
	td code {
		display: inline-block;
		min-width: 16ch;
	}
</style>
