<script lang="ts">
	import Icon from '#lib/components/icon.svelte';

	interface Props {
		/** Coluna para onde o card vai se for aprovado. */
		next: string | undefined;
		onapprove: () => Promise<void>;
		onreject: (comment: string) => Promise<void>;
	}

	let { next, onapprove, onreject }: Props = $props();

	let rejecting = $state(false);
	let comment = $state('');

	async function reject(event: SubmitEvent) {
		event.preventDefault();
		await onreject(comment);
	}
</script>

<div class="review" role="group" aria-label="Review">
	{#if rejecting}
		<form onsubmit={reject}>
			<textarea bind:value={comment} rows="3" aria-label="What should change?" required></textarea>
			<div class="actions">
				<button type="button" onclick={() => (rejecting = false)}>Back</button>
				<button class="primary">Send and run again</button>
			</div>
		</form>
	{:else}
		<div class="bar">
			<Icon name="hand" size={24} />
			<p>
				<strong>Waiting for your approval</strong>
				{#if next}<br />Approving moves the card to {next}.{/if}
			</p>
			<div class="actions">
				<button type="button" onclick={() => (rejecting = true)}>Request changes</button>
				<button type="button" class="primary" onclick={onapprove}>
					<Icon name="check" />Approve
				</button>
			</div>
		</div>
	{/if}
</div>

<style>
	.review {
		padding: var(--space-4) var(--space-6);
		border-top: var(--px) solid var(--color-accent);
	}

	form {
		display: grid;
		gap: var(--space-3);
	}

	.bar {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-3);
	}

	p {
		flex: 1;
		min-width: 14rem;
		margin: 0;
		font-size: var(--font-size-1);
	}

	strong {
		font-size: var(--font-size-2);
	}
</style>
