<script lang="ts">
	interface Props {
		onclose: () => void;
		/** Rejeita se o server recusar; o diálogo continua aberto. */
		oncreate: (name: string) => Promise<void>;
	}

	let { onclose, oncreate }: Props = $props();

	let name = $state('');
	let error = $state('');

	// showModal() dá foco preso e fechamento com Esc sem código extra.
	function open(dialog: HTMLDialogElement) {
		dialog.showModal();
	}

	async function create(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		try {
			await oncreate(name);
		} catch (cause) {
			error = cause instanceof Error ? cause.message : String(cause);
		}
	}
</script>

<dialog class="modal" {@attach open} {onclose} aria-label="New board">
	<form onsubmit={create}>
		<h2>New board</h2>
		<label>Name <input bind:value={name} /></label>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<div class="actions">
			<button type="button" onclick={onclose}>Cancel</button>
			<button class="primary">Create board</button>
		</div>
	</form>
</dialog>
