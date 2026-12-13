<script lang="ts">
	import type { Run } from '#lib/types.ts';

	let { run }: { run: Run } = $props();

	const labels: Record<Run['status'], string> = {
		queued: 'Queued',
		running: 'Running…',
		succeeded: 'Success',
		failed: 'Failed',
		canceled: 'Canceled'
	};

	// Depois de terminar, o que importa é a sua resposta.
	let look = $derived(run.review || run.status);
	let label = $derived(
		run.review === 'pending'
			? 'Awaiting approval'
			: run.review === 'approved'
				? 'Approved'
				: labels[run.status]
	);
</script>

<span class={look}>{label}</span>

<style>
	span {
		font-size: var(--font-size-1);
		font-weight: 600;
		color: var(--color-text-muted);
	}

	.running {
		color: var(--color-accent);
	}

	.succeeded,
	.approved {
		color: var(--color-success);
	}

	.pending {
		color: var(--color-warning);
	}

	.failed {
		color: var(--color-danger);
	}
</style>
