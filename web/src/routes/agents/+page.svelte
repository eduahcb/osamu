<script lang="ts">
	import { invalidate } from '$app/navigation';
	import { resolve } from '$app/paths';
	import * as agentsApi from '#lib/api/agents.ts';
	import ConfirmDialog from '#lib/components/confirm-dialog.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
	import Icon from '#lib/components/icon.svelte';
	import PagedList from '#lib/components/paged-list.svelte';
	import { listQuery } from '#lib/list-query.ts';
	import type { Agent } from '#lib/types.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let removing = $state<Agent>();

	const date = new Intl.DateTimeFormat('en', { dateStyle: 'medium' });
	const address = (q: string, page: number) => resolve('/agents') + listQuery(q, page);
	async function remove(id: number) {
		await agentsApi.deleteAgent(id);
		await invalidate('app:agents');
	}
</script>

<main class="page">
	<header class="list-header">
		<h1>Agents</h1>
		{#if data.hasAgents}
			<a class="button primary" href={resolve('/agents/new')}><Icon name="plus" />New agent</a>
		{/if}
	</header>

	{#if !data.hasAgents}
		<EmptyState
			icon="agent"
			title="No agents yet"
			message="An agent has a role, an ordered list of skills, a model and permissions."
		>
			<a class="button primary" href={resolve('/agents/new')}><Icon name="plus" />New agent</a>
			{#if data.skills.length === 0}
				<a href={resolve('/skills')}>Write a skill first</a>
			{/if}
		</EmptyState>
	{:else}
		<PagedList
			caption="Agents"
			noun="agent"
			columns={['Name', 'Version', 'Model', 'Created', 'Actions']}
			list={data.agents}
			q={data.q}
			{address}
		>
			{#snippet row(agent: Agent)}
				<td>
					<!-- não alarga a coluna: o que não cabe vira "…" -->
					<div class="summary">
						<strong>{agent.name}</strong>
						{#if agent.description}
							<small title={agent.description}>{agent.description}</small>
						{/if}
					</div>
				</td>
				<td>v{agent.version}</td>
				<td class="nowrap">{agent.model || 'Runner default'}</td>
				<td><time datetime={agent.created_at}>{date.format(new Date(agent.created_at))}</time></td>
				<td class="nowrap">
					<a
						class="button"
						href={resolve('/agents/[id]', { id: String(agent.id) })}
						aria-label="Edit {agent.name}"
					>
						Edit
					</a>
					<button
						class="danger"
						onclick={() => (removing = agent)}
						aria-label="Remove {agent.name}"
					>
						Remove
					</button>
				</td>
			{/snippet}
		</PagedList>
	{/if}
</main>

{#if removing}
	<ConfirmDialog
		title="Remove agent"
		message="“{removing.name}” and its versions are deleted."
		action="Remove"
		onclose={() => (removing = undefined)}
		onconfirm={() => remove(removing!.id)}
	/>
{/if}
