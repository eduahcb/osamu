<script lang="ts">
	import { invalidate } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { createRepository, deleteRepository } from '#lib/api/repositories.ts';
	import ConfirmDialog from '#lib/components/confirm-dialog.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
	import Icon from '#lib/components/icon.svelte';
	import PagedList from '#lib/components/paged-list.svelte';
	import NewRepositoryDialog from '#lib/components/repository/new-repository-dialog.svelte';
	import { listQuery } from '#lib/list-query.ts';
	import type { Repository, RepositoryInput } from '#lib/types.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let adding = $state(false);
	let removing = $state<Repository>();

	const date = new Intl.DateTimeFormat('en', { dateStyle: 'medium' });
	const address = (q: string, page: number) => resolve('/repositories') + listQuery(q, page);

	async function change(action: Promise<unknown>) {
		await action;
		await invalidate('app:repositories');
	}
</script>

<main class="page">
	<header class="list-header">
		<h1>Repositories</h1>
		{#if data.hasRepositories}
			<button class="primary" onclick={() => (adding = true)}>
				<Icon name="plus" />Add repository
			</button>
		{/if}
	</header>

	{#if !data.hasRepositories}
		<EmptyState
			icon="github"
			title="Start with an integration"
			message="Connect GitHub to pick your repositories instead of typing local paths."
		>
			<a class="button primary" href={resolve('/integrations')}>Connect GitHub</a>
			<button type="button" class="icon" onclick={() => (adding = true)}>
				Or add a local folder
			</button>
		</EmptyState>
	{:else}
		<PagedList
			caption="Repositories"
			noun="repository"
			columns={['Name', 'Path', 'Added', 'Actions']}
			wide={1}
			list={data.repositories}
			q={data.q}
			{address}
		>
			{#snippet row(repository: Repository)}
				<td><strong>{repository.name}</strong></td>
				<td><code>{repository.path}</code></td>
				<td>
					<time datetime={repository.created_at}>
						{date.format(new Date(repository.created_at))}
					</time>
				</td>
				<td>
					<button
						class="danger"
						aria-label="Remove {repository.name}"
						onclick={() => (removing = repository)}
					>
						Remove
					</button>
				</td>
			{/snippet}
		</PagedList>
	{/if}
</main>

{#if adding}
	<NewRepositoryDialog
		onclose={() => (adding = false)}
		oncreate={(input: RepositoryInput) => change(createRepository(input))}
	/>
{/if}

{#if removing}
	<ConfirmDialog
		title="Remove repository"
		message="Osamu forgets “{removing.name}”. The folder on your computer is not touched."
		action="Remove"
		onclose={() => (removing = undefined)}
		onconfirm={() => change(deleteRepository(removing!.id))}
	/>
{/if}

<style>
	/* no celular a pasta quebra, mas não vira uma coluna de letras: a tabela rola */
	td code {
		display: inline-block;
		min-width: 16ch;
	}
</style>
