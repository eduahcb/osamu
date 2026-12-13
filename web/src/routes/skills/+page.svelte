<script lang="ts">
	import { invalidate } from '$app/navigation';
	import * as skillsApi from '#lib/api/skills.ts';
	import SkillDialog from '#lib/components/library/skill-dialog.svelte';
	import type { Skill, SkillInput } from '#lib/types.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	// null: fechado. Sem skill: criando uma nova.
	let editing = $state<{ skill: Skill | undefined } | null>(null);
	let error = $state('');

	async function save(input: SkillInput) {
		await skillsApi.saveSkill(input, editing?.skill?.id);
		await invalidate('app:skills');
	}

	async function remove(id: number) {
		error = '';
		try {
			await skillsApi.deleteSkill(id);
		} catch (cause) {
			error = cause instanceof Error ? cause.message : String(cause);
		}
		await invalidate('app:skills');
	}
</script>

<main class="page">
	<h1>Skills</h1>
	<p>A skill is the step-by-step of one task, with its reference material.</p>

	{#if error}<p class="error" role="alert">{error}</p>{/if}

	<ul class="list">
		{#each data.skills as skill (skill.id)}
			<li class="frame">
				<div>
					<strong>{skill.name}</strong> <small>v{skill.version}</small>
					<p>{skill.description}</p>
				</div>
				<div class="actions">
					<button onclick={() => (editing = { skill })} aria-label="Edit {skill.name}">Edit</button>
					<button class="danger" onclick={() => remove(skill.id)} aria-label="Remove {skill.name}">
						Remove
					</button>
				</div>
			</li>
		{:else}
			<li>No skills yet.</li>
		{/each}
	</ul>

	<button class="primary" onclick={() => (editing = { skill: undefined })}>New skill</button>
</main>

{#if editing}
	<SkillDialog skill={editing.skill} onclose={() => (editing = null)} onsave={save} />
{/if}
