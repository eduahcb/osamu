<script lang="ts">
	import Icon from '#lib/components/icon.svelte';
	import type { IconName } from '#lib/icons.ts';
	import { ago } from '#lib/time.ts';
	import type { Run } from '#lib/types.ts';

	/** `timed` mostra há quanto tempo está assim. */
	let { run, timed = false }: { run: Run; timed?: boolean } = $props();

	const labels: Record<Run['status'], string> = {
		queued: 'Queued',
		running: 'Running…',
		succeeded: 'Success',
		failed: 'Failed',
		canceled: 'Canceled'
	};
	const icons: Record<string, IconName> = {
		queued: 'clock',
		running: 'loader',
		succeeded: 'check',
		approved: 'check',
		pending: 'hand',
		failed: 'warning',
		canceled: 'close'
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

	let now = $state(Date.now());
	$effect(() => {
		if (!timed) return;
		const timer = setInterval(() => (now = Date.now()), 30_000);
		return () => clearInterval(timer);
	});
	let since = $derived(run.finished_at ?? run.started_at ?? run.created_at);
</script>

<span class="badge {look}">
	<Icon name={icons[look] ?? icons[run.status]} />
	<span>{label}</span>
	{#if timed}<time datetime={since}>{ago(since, now)}</time>{/if}
</span>

<style>
	.badge {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		font-size: var(--font-size-1);
		color: var(--color-text-muted);
	}

	time {
		margin-left: auto;
		color: var(--color-text-muted);
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}

	.running {
		color: var(--color-info);
	}

	.running :global(svg) {
		animation: spin 1s steps(8) infinite;
	}

	.succeeded,
	.approved {
		color: var(--color-accent);
	}

	.pending {
		color: var(--color-text);
		font-weight: 700;
	}

	.failed {
		color: var(--color-danger);
	}

	@keyframes spin {
		to {
			transform: rotate(1turn);
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.running :global(svg) {
			animation: none;
		}
	}
</style>
