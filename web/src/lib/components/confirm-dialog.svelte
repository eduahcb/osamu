<script lang="ts">
	interface Props {
		title: string;
		message: string;
		/** O texto do botão que confirma. */
		action: string;
		onclose: () => void;
		/** Rejeita se o server recusar; o diálogo continua aberto e mostra o motivo. */
		onconfirm: () => Promise<unknown>;
	}

	let { title, message, action, onclose, onconfirm }: Props = $props();

	let error = $state('');

	function open(dialog: HTMLDialogElement) {
		dialog.showModal();
	}

	async function confirm(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		try {
			await onconfirm();
			onclose();
		} catch (cause) {
			error = cause instanceof Error ? cause.message : String(cause);
		}
	}
</script>

<dialog class="modal" {@attach open} {onclose} aria-label={title}>
	<form onsubmit={confirm}>
		<h2>{title}</h2>
		<p>{message}</p>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<div class="actions">
			<button type="button" onclick={onclose}>Cancel</button>
			<button class="danger">{action}</button>
		</div>
	</form>
</dialog>
