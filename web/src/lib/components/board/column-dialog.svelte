<script lang="ts">
	import { untrack } from 'svelte';
	import type { Agent, Column, ColumnConfig } from '#lib/types.ts';

	interface Props {
		column: Column;
		agents: Agent[];
		onclose: () => void;
		/** Rejeita se o server recusar; o diálogo continua aberto. */
		onsave: (config: ColumnConfig) => Promise<void>;
	}

	let { column, agents, onclose, onsave }: Props = $props();

	let agentId = $state(untrack(() => column.agent_id));
	let produces = $state(untrack(() => column.produces));
	let advance = $state(untrack(() => column.advance));
	let error = $state('');

	function open(dialog: HTMLDialogElement) {
		dialog.showModal();
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		try {
			await onsave({ agent_id: agentId, produces, advance });
			onclose();
		} catch (cause) {
			error = cause instanceof Error ? cause.message : String(cause);
		}
	}
</script>

<dialog class="modal" {@attach open} {onclose} aria-label="Configure column">
	<form onsubmit={save}>
		<h2>{column.name}</h2>
		<label>
			Agent
			<select bind:value={agentId}>
				<option value={null}>No agent</option>
				{#each agents as agent (agent.id)}
					<option value={agent.id}>{agent.name}</option>
				{/each}
			</select>
		</label>
		{#if agentId === null}
			<p role="status">Choose an agent to enable the options below.</p>
		{/if}
		<label>
			Produces
			<input bind:value={produces} placeholder="Plan" disabled={agentId === null} />
			<small>Optional. A markdown field the agent fills in on the card.</small>
		</label>
		<label>
			When the agent finishes
			<select bind:value={advance} disabled={agentId === null}>
				<option value="manual">Stay in this column</option>
				<option value="approval">Wait for my approval, then advance</option>
				<option value="auto">Advance automatically</option>
			</select>
		</label>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<div class="actions">
			<button type="button" onclick={onclose}>Cancel</button>
			<button class="primary">Save</button>
		</div>
	</form>
</dialog>

<style>
	small {
		color: var(--color-text-muted);
	}
</style>
