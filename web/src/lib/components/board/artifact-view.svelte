<script lang="ts">
	import { untrack } from 'svelte';
	import Markdown from '#lib/components/markdown.svelte';
	import type { Artifact } from '#lib/types.ts';

	interface Props {
		artifact: Artifact;
		/** Com o agente trabalhando, não se edita. */
		disabled: boolean;
		onsave: (content: string) => Promise<void>;
	}

	let { artifact, disabled, onsave }: Props = $props();

	let draft = $state(untrack(() => artifact.content));
	let editing = $state(false);

	async function save(event: SubmitEvent) {
		event.preventDefault();
		await onsave(draft);
		editing = false;
	}
</script>

{#if editing}
	<form onsubmit={save}>
		<textarea bind:value={draft} rows="14" aria-label={artifact.name}></textarea>
		<div class="actions">
			<button
				type="button"
				onclick={() => {
					draft = artifact.content;
					editing = false;
				}}
			>
				Cancel
			</button>
			<button class="primary" {disabled}>Save</button>
		</div>
	</form>
{:else}
	<div class="document"><Markdown source={artifact.content} /></div>
	<div class="actions">
		<small>v{artifact.version}{artifact.run_id === null ? ', edited by you' : ''}</small>
		<button type="button" {disabled} onclick={() => (editing = true)}>Edit</button>
	</div>
{/if}

<style>
	.document {
		max-width: 70ch;
		margin-bottom: var(--space-4);
	}

	small {
		margin-right: auto;
		color: var(--color-text-muted);
	}
</style>
