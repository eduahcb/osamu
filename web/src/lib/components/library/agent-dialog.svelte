<script lang="ts">
	import { untrack } from 'svelte';
	import Icon from '#lib/components/icon.svelte';
	import type { Agent, AgentInput, Skill } from '#lib/types.ts';

	interface Props {
		agent: Agent | undefined;
		skills: Skill[];
		onclose: () => void;
		/** Rejeita se o server recusar; o diálogo continua aberto. */
		onsave: (input: AgentInput) => Promise<void>;
	}

	let { agent, skills, onclose, onsave }: Props = $props();

	let name = $state(untrack(() => agent?.name ?? ''));
	let description = $state(untrack(() => agent?.description ?? ''));
	let instructions = $state(untrack(() => agent?.instructions ?? ''));
	let model = $state(untrack(() => agent?.model ?? ''));
	let tools = $state(untrack(() => [...(agent?.tools ?? ['read', 'edit'])]));
	let skillIds = $state(untrack(() => [...(agent?.skill_ids ?? [])]));
	let error = $state('');

	let names = $derived(new Map(skills.map((skill) => [skill.id, skill.name])));
	let available = $derived(skills.filter((skill) => !skillIds.includes(skill.id)));

	function open(dialog: HTMLDialogElement) {
		dialog.showModal();
	}

	function add(event: Event & { currentTarget: HTMLSelectElement }) {
		const id = Number(event.currentTarget.value);
		if (id) skillIds.push(id);
		event.currentTarget.value = '';
	}

	function moveUp(index: number) {
		skillIds.splice(index - 1, 2, skillIds[index], skillIds[index - 1]);
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		try {
			await onsave({ name, description, instructions, model, tools, skill_ids: skillIds });
			onclose();
		} catch (cause) {
			error = cause instanceof Error ? cause.message : String(cause);
		}
	}
</script>

<dialog class="modal" {@attach open} {onclose} aria-label="Agent">
	<form onsubmit={save}>
		<h2>{agent ? `Edit agent (v${agent.version})` : 'New agent'}</h2>
		<label>Name <input bind:value={name} required /></label>
		<label>
			Description
			<input bind:value={description} placeholder="What this agent is for" />
			<small>Only to help you find it. Not sent to the model.</small>
		</label>
		<label>
			Instructions
			<textarea bind:value={instructions} rows="6"></textarea>
			<small>The agent's role and rules. Always sent to the model.</small>
		</label>

		<fieldset class="skills">
			<legend>Skills, in order</legend>
			{#if skillIds.length > 0}
				<ol>
					{#each skillIds as id, index (id)}
						<li>
							<span>{names.get(id)}</span>
							<button
								type="button"
								disabled={index === 0}
								aria-label="Move {names.get(id)} up"
								onclick={() => moveUp(index)}
							>
								<Icon name="arrow-up" />
							</button>
							<button
								type="button"
								class="danger"
								aria-label="Remove {names.get(id)}"
								onclick={() => skillIds.splice(index, 1)}
							>
								<Icon name="trash" />
							</button>
						</li>
					{/each}
				</ol>
			{/if}
			<select aria-label="Add skill" onchange={add} disabled={available.length === 0}>
				<option value="">Add skill…</option>
				{#each available as skill (skill.id)}
					<option value={skill.id}>{skill.name}</option>
				{/each}
			</select>
		</fieldset>

		<label>Model <input bind:value={model} placeholder="runner default" /></label>
		<fieldset class="tools">
			<legend>Permissions</legend>
			<label><input type="checkbox" value="read" bind:group={tools} /> Read files</label>
			<label><input type="checkbox" value="edit" bind:group={tools} /> Edit files</label>
		</fieldset>

		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<div class="actions">
			<button type="button" onclick={onclose}>Cancel</button>
			<button class="primary" disabled={tools.length === 0}>Save</button>
		</div>
	</form>
</dialog>

<style>
	fieldset {
		border: 2px solid var(--color-border);
	}

	.skills {
		display: grid;
		gap: var(--space-2);
	}

	.tools {
		display: flex;
		gap: var(--space-4);
	}

	.tools label {
		display: flex;
		align-items: center;
	}

	ol {
		margin: 0;
	}

	li span {
		margin-right: var(--space-2);
	}
</style>
