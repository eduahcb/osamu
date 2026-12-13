<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { untrack } from 'svelte';
	import { saveSkill } from '#lib/api/skills.ts';
	import MarkdownField from '#lib/components/editor/markdown-field.svelte';
	import UnsavedGuard from '#lib/components/editor/unsaved-guard.svelte';
	import Icon from '#lib/components/icon.svelte';
	import { parseSkillMarkdown } from '#lib/skill-markdown.ts';
	import type { Skill } from '#lib/types.ts';

	let { skill }: { skill?: Skill } = $props();

	let name = $state(untrack(() => skill?.name ?? ''));
	let description = $state(untrack(() => skill?.description ?? ''));
	let body = $state(untrack(() => skill?.body ?? ''));
	// "key" mantém cada bloco com o seu estado quando outro é removido.
	let next = 0;
	const reference = (name: string, content: string) => ({ key: next++, name, content });
	let references = $state(
		untrack(() => skill?.references.map((r) => reference(r.name, r.content)) ?? [])
	);
	let imported = $state(0);
	let error = $state('');
	let saved = false;

	const input = () => ({
		name,
		description,
		body,
		references: references.map(({ name, content }) => ({ name, content }))
	});
	const initial = JSON.stringify(untrack(input));
	const dirty = () => !saved && JSON.stringify(input()) !== initial;

	async function importSkill(event: Event & { currentTarget: HTMLInputElement }) {
		const file = event.currentTarget.files?.[0];
		if (!file) return;
		event.currentTarget.value = '';
		const parsed = parseSkillMarkdown(await file.text());
		name = parsed.name || name;
		description = parsed.description || description;
		body = parsed.body;
		imported++;
	}

	async function importReferences(event: Event & { currentTarget: HTMLInputElement }) {
		for (const file of event.currentTarget.files ?? []) {
			const content = await file.text();
			const existing = references.find((r) => r.name === file.name);
			if (existing) existing.content = content;
			else references.push(reference(file.name, content));
		}
		event.currentTarget.value = '';
		imported++;
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		try {
			await saveSkill(input(), skill?.id);
			saved = true;
			await goto(resolve('/skills'));
		} catch (cause) {
			error = cause instanceof Error ? cause.message : String(cause);
		}
	}
</script>

<!-- novalidate: quem valida é o server, e o erro aparece no topo -->
<form class="page" onsubmit={save} novalidate>
	<a class="back" href={resolve('/skills')}><Icon name="arrow-left" />Skills</a>
	<header class="list-header">
		<h1>{skill ? `${skill.name} (v${skill.version})` : 'New skill'}</h1>
		<div class="actions">
			<a class="button" href={resolve('/skills')}>Cancel</a>
			<button class="primary">Save</button>
		</div>
	</header>

	{#if error}<p class="error" role="alert">{error}</p>{/if}

	<div class="fields">
		<label>Name <input bind:value={name} /></label>
		<label>
			Description
			<input bind:value={description} />
			<small>The agent reads this to know when to use the skill.</small>
		</label>
		<label>Import SKILL.md <input type="file" accept=".md" onchange={importSkill} /></label>
	</div>

	<div class="blocks">
		<!-- importar troca o texto inteiro: o bloco volta a mostrar o preview -->
		{#key imported}
			<MarkdownField label="SKILL.md" bind:value={body} />
		{/key}

		<section class="references" aria-label="Files">
			<h2>Files</h2>
			{#each references as item, index (item.key)}
				{#key imported}
					<MarkdownField
						label={item.name || 'New file'}
						collapsible
						bind:name={item.name}
						bind:value={item.content}
						plain={item.name !== '' && !item.name.endsWith('.md')}
						onremove={() => references.splice(index, 1)}
					/>
				{/key}
			{/each}
			<button type="button" onclick={() => references.push(reference('', ''))}>
				<Icon name="plus" />Add file
			</button>
			<label>Import files <input type="file" multiple onchange={importReferences} /></label>
		</section>
	</div>
</form>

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
		margin-bottom: var(--space-6);
	}

	/* uma coluna: primeiro o conteúdo, depois os arquivos que o acompanham */
	.blocks {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-8);
	}

	.references {
		display: grid;
		gap: var(--space-3);
	}

	/* os botões não precisam atravessar a tela */
	.references > button,
	.references > label {
		justify-self: start;
	}

	.references h2 {
		margin: 0;
	}
</style>
