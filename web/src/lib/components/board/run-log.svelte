<script lang="ts">
	import { streamRun } from '#lib/api/runs.ts';
	import type { RunEvent } from '#lib/types.ts';

	let { runId }: { runId: number } = $props();

	let events = $state<RunEvent[]>([]);

	$effect(() => {
		events = [];
		return streamRun(runId, (event) => {
			// Uma reconexão pode repetir linhas já recebidas.
			if (!events.some((known) => known.id === event.id)) events.push(event);
		});
	});

	function line({ data }: RunEvent) {
		const path = typeof data.input?.path === 'string' ? data.input.path : '';
		const text = data.kind === 'tool_call' ? `${data.tool} ${path}` : (data.text ?? '');
		return text.length > 300 ? `${text.slice(0, 300)}…` : text;
	}
</script>

{#if events.length === 0}
	<p>No output yet.</p>
{:else}
	<ol aria-label="Run log">
		{#each events as event (event.id)}
			<li class:failed={event.data.is_error}>
				<strong>{event.data.kind.replace('_', ' ')}</strong>
				{line(event)}
			</li>
		{/each}
	</ol>
{/if}

<style>
	ol {
		max-height: 16rem;
		margin: 0;
		padding: var(--space-2);
		overflow-y: auto;
		list-style: none;
		border: 1px solid var(--color-border);
		border-radius: var(--radius-1);
		font-family: ui-monospace, monospace;
		font-size: var(--font-size-1);
	}

	li {
		white-space: pre-wrap;
		overflow-wrap: anywhere;
	}

	.failed {
		color: var(--color-danger);
	}
</style>
