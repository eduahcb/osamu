<script lang="ts">
	import { ago } from '#lib/time.ts';
	import type { Run } from '#lib/types.ts';

	/** Há quanto tempo a execução está no estado atual. */
	let { run }: { run: Run } = $props();

	let now = $state(Date.now());
	$effect(() => {
		const timer = setInterval(() => (now = Date.now()), 30_000);
		return () => clearInterval(timer);
	});
	let since = $derived(run.finished_at ?? run.started_at ?? run.created_at);
</script>

<time datetime={since}>{ago(since, now)}</time>

<style>
	time {
		color: var(--color-text-muted);
		font-size: var(--font-size-1);
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}
</style>
