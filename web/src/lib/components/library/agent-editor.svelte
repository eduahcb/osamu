<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { untrack } from 'svelte';
	import { saveAgent } from '#lib/api/agents.ts';
	import MarkdownField from '#lib/components/editor/markdown-field.svelte';
	import UnsavedGuard from '#lib/components/editor/unsaved-guard.svelte';
	import Icon from '#lib/components/icon.svelte';
	import SkillDrawer from '#lib/components/library/skill-drawer.svelte';
	import SkillWorkflow from '#lib/components/library/skill-workflow.svelte';
	import type { Agent, Skill } from '#lib/types.ts';

	let { agent, skills }: { agent?: Agent; skills: Skill[] } = $props();

	let name = $state(untrack(() => agent?.name ?? ''));
	let description = $state(untrack(() => agent?.description ?? ''));
	let instructions = $state(untrack(() => agent?.instructions ?? ''));
	let model = $state(untrack(() => agent?.model ?? ''));
	let tools = $state(untrack(() => [...(agent?.tools ?? ['read', 'edit'])]));
	let skillIds = $state(untrack(() => [...(agent?.skill_ids ?? [])]));
	// null: fechada. Sem "viewing", a drawer é a de adicionar.
	let drawer = $state<{ viewing?: number } | null>(null);
	let error = $state('');
	let saved = false;

	const input = () => ({
		name,
		description,
		instructions,
		model,
		// a ordem das caixas não é uma mudança
		tools: ['read', 'edit'].filter((tool) => tools.includes(tool)),
		skill_ids: [...skillIds]
	});
	const initial = JSON.stringify(untrack(input));
	const dirty = () => !saved && JSON.stringify(input()) !== initial;

	async function save(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		try {
			await saveAgent(input(), agent?.id);
			saved = true;
			await goto(resolve('/agents'));
		} catch (cause) {
			error = cause instanceof Error ? cause.message : String(cause);
		}
	}
</script>

<!-- novalidate: quem valida é o server, e o erro aparece no topo -->
<form class="page" onsubmit={save} novalidate>
	<a class="back" href={resolve('/agents')}><Icon name="arrow-left" />Agents</a>
	<header class="list-header">
		<h1>{agent ? `${agent.name} (v${agent.version})` : 'New agent'}</h1>
		<div class="actions">
			<a class="button" href={resolve('/agents')}>Cancel</a>
			<button class="primary" disabled={tools.length === 0}>Save</button>
		</div>
	</header>

	{#if error}<p class="error" role="alert">{error}</p>{/if}

	<div class="fields">
		<label>Name <input bind:value={name} /></label>
		<label>
			Description
			<input bind:value={description} placeholder="What this agent is for" />
			<small>Only to help you find it. Not sent to the model.</small>
		</label>
		<label>Model <input bind:value={model} placeholder="runner default" /></label>
	</div>

	<fieldset>
		<legend>Permissions</legend>
		<label><input type="checkbox" value="read" bind:group={tools} /> Read files</label>
		<label><input type="checkbox" value="edit" bind:group={tools} /> Edit files</label>
	</fieldset>

	<div class="columns">
		<div>
			<MarkdownField label="Instructions" bind:value={instructions} />
			<small>The agent's role and rules. Always sent to the model.</small>
		</div>
		<SkillWorkflow
			{skills}
			bind:ids={skillIds}
			onview={(id: number) => (drawer = { viewing: id })}
			onadd={() => (drawer = {})}
		/>
	</div>
</form>

{#if drawer}
	<SkillDrawer
		{skills}
		added={skillIds}
		viewing={drawer.viewing}
		onadd={(id: number) => {
			skillIds.push(id);
			drawer = null;
		}}
		onremove={(id: number) => {
			skillIds = skillIds.filter((other) => other !== id);
			drawer = null;
		}}
		onclose={() => (drawer = null)}
	/>
{/if}

<UnsavedGuard {dirty} />

<style>
	.back {
		display: inline-flex;
		align-items: center;
		gap: var(--space-2);
		margin-bottom: var(--space-3);
		font-size: var(--font-size-1);
	}

	.fields {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(18rem, 100%), 1fr));
		align-items: start;
		gap: var(--space-4);
		margin-bottom: var(--space-4);
	}

	fieldset {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-6);
		margin: 0 0 var(--space-6);
		border: 2px solid var(--color-border);
	}

	fieldset label {
		display: flex;
		align-items: center;
		gap: var(--space-2);
	}

	.columns {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		align-items: start;
		gap: var(--space-8);
	}

	@media (width >= 70rem) {
		.columns {
			grid-template-columns: minmax(0, 1fr) 22rem;
		}
	}
</style>
