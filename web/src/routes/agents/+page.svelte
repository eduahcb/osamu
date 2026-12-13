<script lang="ts">
	import { invalidate } from '$app/navigation';
	import * as agentsApi from '#lib/api/agents.ts';
	import AgentDialog from '#lib/components/library/agent-dialog.svelte';
	import type { Agent, AgentInput } from '#lib/types.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	// null: fechado. Sem agente: criando um novo.
	let editing = $state<{ agent: Agent | undefined } | null>(null);
	let error = $state('');
	let names = $derived(new Map(data.skills.map((skill) => [skill.id, skill.name])));

	async function save(input: AgentInput) {
		await agentsApi.saveAgent(input, editing?.agent?.id);
		await invalidate('app:agents');
	}

	async function remove(id: number) {
		error = '';
		try {
			await agentsApi.deleteAgent(id);
		} catch (cause) {
			error = cause instanceof Error ? cause.message : String(cause);
		}
		await invalidate('app:agents');
	}
</script>

<main class="page">
	<h1>Agents</h1>
	<p>An agent has a role, an ordered list of skills, a model and permissions.</p>

	{#if error}<p class="error" role="alert">{error}</p>{/if}

	<ul class="list">
		{#each data.agents as agent (agent.id)}
			<li class="frame">
				<div>
					<strong>{agent.name}</strong> <small>v{agent.version}</small>
					<p>{agent.skill_ids.map((id) => names.get(id)).join(' → ') || 'No skills'}</p>
				</div>
				<div class="actions">
					<button onclick={() => (editing = { agent })} aria-label="Edit {agent.name}">Edit</button>
					<button class="danger" onclick={() => remove(agent.id)} aria-label="Remove {agent.name}">
						Remove
					</button>
				</div>
			</li>
		{:else}
			<li>No agents yet.</li>
		{/each}
	</ul>

	<button class="primary" onclick={() => (editing = { agent: undefined })}>New agent</button>
</main>

{#if editing}
	<AgentDialog
		agent={editing.agent}
		skills={data.skills}
		onclose={() => (editing = null)}
		onsave={save}
	/>
{/if}
