<script lang="ts">
	import { invalidate } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { createRepository, deleteRepository } from '#lib/api/repositories.ts';
	import ConfirmDialog from '#lib/components/confirm-dialog.svelte';
	import DataTable from '#lib/components/data-table.svelte';
	import Icon from '#lib/components/icon.svelte';
	import Pagination from '#lib/components/pagination.svelte';
	import NewRepositoryDialog from '#lib/components/repository/new-repository-dialog.svelte';
	import SearchFilter from '#lib/components/search-filter.svelte';
	import { listQuery } from '#lib/list-query.ts';
	import type { Repository, RepositoryInput } from '#lib/types.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let adding = $state(false);
	let removing = $state<Repository>();

	const date = new Intl.DateTimeFormat('en', { dateStyle: 'medium' });
	const address = (q: string, page: number) => resolve('/repositories') + listQuery(q, page);
	let pages = $derived(Math.ceil(data.repositories.total / data.repositories.page_size));

	async function change(action: Promise<unknown>) {
		await action;
		await invalidate('app:repositories');
	}
</script>

<main class="page">
	<header>
		<h1>Repositories</h1>
		{#if data.hasRepositories}
			<button class="primary" onclick={() => (adding = true)}>
				<Icon name="plus" />Add repository
			</button>
		{/if}
	</header>

	{#if !data.hasRepositories}
		<section class="frame empty">
			<Icon name="github" size={48} />
			<h2>Start with an integration</h2>
			<p>Connect GitHub to pick your repositories instead of typing local paths.</p>
			<a class="button primary" href={resolve('/integrations')}>Connect GitHub</a>
			<button type="button" class="icon" onclick={() => (adding = true)}>
				Or add a local folder
			</button>
		</section>
	{:else}
		<div class="filters">
			<SearchFilter label="Search repositories" q={data.q} address={(q: string) => address(q, 1)} />
		</div>

		{#if data.repositories.items.length > 0}
			<DataTable
				caption="Repositories"
				columns={['Name', 'Path', 'Added', 'Actions']}
				wide={1}
				items={data.repositories.items}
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
			</DataTable>
		{:else if data.repositories.total === 0}
			<p role="status">No repository matches “{data.q}”.</p>
		{:else}
			<p role="status">
				Nothing on this page.
				<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- address() usa resolve -->
				<a href={address(data.q, 1)}>Go to the first one</a>
			</p>
		{/if}

		<Pagination page={data.repositories.page} {pages} href={(n: number) => address(data.q, n)} />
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

	/* no celular a pasta quebra, mas não vira uma coluna de letras: a tabela rola */
	td code {
		display: inline-block;
		min-width: 16ch;
	}

	.empty {
		display: grid;
		justify-items: center;
		gap: var(--space-4);
		max-width: 34rem;
		margin: var(--space-8) auto;
		padding: var(--space-8) var(--space-6);
		text-align: center;
	}

	.empty h2,
	.empty p {
		margin: 0;
	}
</style>
