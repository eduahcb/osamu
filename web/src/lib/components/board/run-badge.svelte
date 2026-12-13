<script lang="ts">
	import type { Run } from '#lib/types.ts';

	let { status }: { status: Run['status'] } = $props();

	const labels: Record<Run['status'], string> = {
		queued: 'Queued',
		running: 'Running…',
		succeeded: 'Ready for review',
		failed: 'Failed',
		canceled: 'Canceled'
	};
</script>

<span class={status}>{labels[status]}</span>

<style>
	span {
		font-size: var(--font-size-1);
		font-weight: 600;
		color: var(--color-text-muted);
	}

	.running {
		color: var(--color-accent);
	}

	.succeeded {
		color: var(--color-success);
	}

	.failed {
		color: var(--color-danger);
	}
</style>
