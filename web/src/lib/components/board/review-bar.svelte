<script lang="ts">
	interface Props {
		onapprove: () => Promise<void>;
		onreject: (comment: string) => Promise<void>;
	}

	let { onapprove, onreject }: Props = $props();

	let rejecting = $state(false);
	let comment = $state('');

	async function reject(event: SubmitEvent) {
		event.preventDefault();
		await onreject(comment);
	}
</script>

<div class="review" role="group" aria-label="Review">
	<strong>Waiting for your approval</strong>
	{#if rejecting}
		<form onsubmit={reject}>
			<textarea bind:value={comment} rows="3" aria-label="What should change?" required></textarea>
			<div class="actions">
				<button type="button" onclick={() => (rejecting = false)}>Back</button>
				<button class="primary">Send and run again</button>
			</div>
		</form>
	{:else}
		<div class="actions">
			<button type="button" onclick={() => (rejecting = true)}>Request changes</button>
			<button type="button" class="primary" onclick={onapprove}>Approve</button>
		</div>
	{/if}
</div>

<style>
	.review,
	form {
		display: grid;
		gap: var(--space-2);
	}

	.review {
		padding: var(--space-3);
		border: 1px solid var(--color-warning);
		border-radius: var(--radius-1);
	}
</style>
