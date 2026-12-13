<script lang="ts">
	import { invalidate } from '$app/navigation';
	import { resolve } from '$app/paths';
	import * as agentsApi from '#lib/api/agents.ts';
	import ConfirmDialog from '#lib/components/confirm-dialog.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
	import Icon from '#lib/components/icon.svelte';
	import AgentDialog from '#lib/components/library/agent-dialog.svelte';
	import PagedList from '#lib/components/paged-list.svelte';
	import { listQuery } from '#lib/list-query.ts';
	import type { Agent, AgentInput } from '#lib/types.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	// null: fechado. Sem agente: criando um novo.
	let editing = $state<{ agent: Agent | undefined } | null>(null);
	let removing = $state<Agent>();

	const date = new Intl.DateTimeFormat('en', { dateStyle: 'medium' });
	const address = (q: string, page: number) => resolve('/agents') + listQuery(q, page);
	const create = () => (editing = { agent: undefined });

	async function save(input: AgentInput) {
		await agentsApi.saveAgent(input, editing?.agent?.id);
		await invalidate('app:agents');
	}

	async function remove(id: number) {
		await agentsApi.deleteAgent(id);
		await invalidate('app:agents');
	}
</script>

<main class="page">
	<header class="list-header">
		<h1>Agents</h1>
		{#if data.hasAgents}
			<button class="primary" onclick={create}><Icon name="plus" />New agent</button>
		{/if}
	</header>

	{#if !data.hasAgents}
		<EmptyState
			icon="agent"
			title="No agents yet"
			message="An agent has a role, an ordered list of skills, a model and permissions."
		>
			<button class="primary" onclick={create}><Icon name="plus" />New agent</button>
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
					<button onclick={() => (editing = { agent })} aria-label="Edit {agent.name}">Edit</button>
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

{#if editing}
	<AgentDialog
		agent={editing.agent}
		skills={data.skills}
		onclose={() => (editing = null)}
		onsave={save}
	/>
{/if}

{#if removing}
	<ConfirmDialog
		title="Remove agent"
		message="“{removing.name}” and its versions are deleted."
		action="Remove"
		onclose={() => (removing = undefined)}
		onconfirm={() => remove(removing!.id)}
	/>
{/if}
