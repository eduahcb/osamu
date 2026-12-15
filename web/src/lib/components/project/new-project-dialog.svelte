<script lang="ts">
	import * as v from 'valibot';
	import { ProjectInputSchema, type ProjectInput } from '#lib/api/projects.ts';

	interface Props {
		onclose: () => void;
		/** Rejeita se o server recusar; o diálogo continua aberto. */
		oncreate: (input: ProjectInput) => Promise<unknown>;
	}

	let { onclose, oncreate }: Props = $props();

	let name = $state('');
	let path = $state('');
	let error = $state('');

	function open(dialog: HTMLDialogElement) {
		dialog.showModal();
	}

	async function create(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		const input = v.safeParse(ProjectInputSchema, { name, path });
		if (!input.success) {
			error = input.issues[0].message;
			return;
		}
		try {
			await oncreate(input.output);
			onclose();
		} catch (cause) {
			error = cause instanceof Error ? cause.message : String(cause);
		}
	}
</script>

<dialog class="modal" {@attach open} {onclose} aria-label="Add project">
	<form onsubmit={create} novalidate>
		<h2>Add project</h2>
		<label>Name <input bind:value={name} placeholder="backend" /></label>
		<label>Path <input bind:value={path} placeholder="/path/to/repo" /></label>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<div class="actions">
			<button type="button" onclick={onclose}>Cancel</button>
			<button class="primary">Add project</button>
		</div>
	</form>
</dialog>
