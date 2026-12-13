<script lang="ts">
	import { untrack } from 'svelte';
	import { parseSkillMarkdown } from '#lib/skill-markdown.ts';
	import type { Skill, SkillInput } from '#lib/types.ts';

	interface Props {
		skill: Skill | undefined;
		onclose: () => void;
		/** Rejeita se o server recusar; o diálogo continua aberto. */
		onsave: (input: SkillInput) => Promise<void>;
	}

	let { skill, onclose, onsave }: Props = $props();

	let name = $state(untrack(() => skill?.name ?? ''));
	let description = $state(untrack(() => skill?.description ?? ''));
	let body = $state(untrack(() => skill?.body ?? ''));
	let references = $state(untrack(() => skill?.references.map((r) => ({ ...r })) ?? []));
	let error = $state('');

	function open(dialog: HTMLDialogElement) {
		dialog.showModal();
	}

	async function importSkill(event: Event & { currentTarget: HTMLInputElement }) {
		const file = event.currentTarget.files?.[0];
		if (!file) return;
		const parsed = parseSkillMarkdown(await file.text());
		name = parsed.name || name;
		description = parsed.description || description;
		body = parsed.body;
		event.currentTarget.value = '';
	}

	async function importReferences(event: Event & { currentTarget: HTMLInputElement }) {
		for (const file of event.currentTarget.files ?? []) {
			const content = await file.text();
			const existing = references.find((r) => r.name === file.name);
			if (existing) existing.content = content;
			else references.push({ name: file.name, content });
		}
		event.currentTarget.value = '';
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		try {
			await onsave({ name, description, body, references });
			onclose();
		} catch (cause) {
			error = cause instanceof Error ? cause.message : String(cause);
		}
	}
</script>

<dialog class="modal" {@attach open} {onclose} aria-label="Skill">
	<form onsubmit={save}>
		<h2>{skill ? `Edit skill (v${skill.version})` : 'New skill'}</h2>
		<label>Import SKILL.md <input type="file" accept=".md" onchange={importSkill} /></label>
		<label>Name <input bind:value={name} required /></label>
		<label>
			Description
			<input bind:value={description} required />
			<small>The agent reads this to know when to use the skill.</small>
		</label>
		<label>Content <textarea bind:value={body} rows="10" required></textarea></label>

		<fieldset>
			<legend>References</legend>
			{#each references as reference, index (index)}
				<div class="reference">
					<input bind:value={reference.name} aria-label="Reference name" required />
					<button
						type="button"
						class="danger"
						aria-label="Remove reference {reference.name}"
						onclick={() => references.splice(index, 1)}
					>
						×
					</button>
					<textarea bind:value={reference.content} rows="4" aria-label="Reference content"
					></textarea>
				</div>
			{/each}
			<button type="button" onclick={() => references.push({ name: '', content: '' })}>
				Add reference
			</button>
			<label>Import files <input type="file" multiple onchange={importReferences} /></label>
		</fieldset>

		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<div class="actions">
			<button type="button" onclick={onclose}>Cancel</button>
			<button class="primary">Save</button>
		</div>
	</form>
</dialog>

<style>
	fieldset,
	.reference {
		display: grid;
		gap: var(--space-2);
	}

	fieldset {
		border: 1px solid var(--color-border);
		border-radius: var(--radius-1);
	}

	.reference {
		grid-template-columns: 1fr auto;
	}

	.reference textarea {
		grid-column: 1 / -1;
	}

	small {
		color: var(--color-text-muted);
	}
</style>
