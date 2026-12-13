<script lang="ts">
	import { untrack } from 'svelte';
	import type { Column, ColumnAgent } from '#lib/types.ts';

	interface Props {
		column: Column;
		onclose: () => void;
		onsave: (agent: ColumnAgent) => Promise<void>;
	}

	let { column, onclose, onsave }: Props = $props();

	let instructions = $state(untrack(() => column.instructions));
	let model = $state(untrack(() => column.model));
	let tools = $state(untrack(() => [...column.tools]));

	function open(dialog: HTMLDialogElement) {
		dialog.showModal();
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		await onsave({ instructions, model, tools });
		onclose();
	}
</script>

<dialog class="modal" {@attach open} {onclose} aria-label="Column agent">
	<form onsubmit={save}>
		<h2>Agent for {column.name}</h2>
		<label>
			Instructions
			<textarea bind:value={instructions} rows="8"></textarea>
			<small>Leave empty for no agent. Cards entering this column run it.</small>
		</label>
		<label>Model <input bind:value={model} placeholder="runner default" /></label>
		<fieldset>
			<legend>Tools</legend>
			<label><input type="checkbox" value="read" bind:group={tools} /> Read files</label>
			<label><input type="checkbox" value="edit" bind:group={tools} /> Edit files</label>
		</fieldset>
		<div class="actions">
			<button type="button" onclick={onclose}>Cancel</button>
			<button class="primary" disabled={tools.length === 0}>Save</button>
		</div>
	</form>
</dialog>

<style>
	fieldset {
		display: flex;
		gap: var(--space-4);
		border: 1px solid var(--color-border);
		border-radius: var(--radius-1);
	}

	fieldset input {
		width: auto;
	}

	small {
		color: var(--color-text-muted);
	}
</style>
