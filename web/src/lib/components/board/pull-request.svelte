<script lang="ts">
	import Icon from '#lib/components/icon.svelte';
	import type { Run } from '#lib/types.ts';

	interface Props {
		branch: string;
		url: string;
		run: Run | undefined;
		onpublish: () => Promise<void>;
	}

	let { branch, url, run, onpublish }: Props = $props();

	let busy = $derived(run?.status === 'queued' || run?.status === 'running');
	let publishing = $derived(busy && run?.kind === 'publish');
	let failure = $derived(run?.kind === 'publish' ? run.error : '');
	// O endereço vem do runner: só vira link se for https.
	let link = $derived(url.startsWith('https://') ? url : '');
</script>

<p>
	This pushes branch <code>{branch}</code> to <code>origin</code> and opens a pull request with your
	<code>gh</code> login.
</p>

{#if link}
	<p><a href={link} target="_blank" rel="external noreferrer">View pull request</a></p>
{/if}
{#if run?.review === 'pending'}
	<p>Approve or request changes before publishing.</p>
{/if}
{#if failure}<p class="error" role="alert">{failure}</p>{/if}

<div class="actions">
	<button class="primary" disabled={busy || run?.review === 'pending'} onclick={onpublish}>
		<Icon name="pr" />{publishing ? 'Publishing…' : link ? 'Push new commits' : 'Open pull request'}
	</button>
</div>

<style>
	p {
		overflow-wrap: anywhere;
	}
</style>
