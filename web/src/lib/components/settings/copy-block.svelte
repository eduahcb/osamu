<script lang="ts">
	import Icon from '#lib/components/icon.svelte';

	let { label, text }: { label: string; text: string } = $props();

	let copied = $state(false);
	let error = $state('');

	async function copy() {
		error = '';
		try {
			await navigator.clipboard.writeText(text);
			copied = true;
		} catch {
			copied = false;
			error = 'Could not copy. Select the text and copy it by hand.';
		}
	}
</script>

<div class="block">
	<pre><code>{text}</code></pre>
	<button type="button" aria-label="Copy: {label}" onclick={copy}>
		<Icon name={copied ? 'check' : 'copy'} />{copied ? 'Copied' : 'Copy'}
	</button>
</div>
<p class="error" role="alert">{error}</p>
<span class="visually-hidden" role="status">{copied ? `Copied: ${label}` : ''}</span>

<style>
	.block {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-start;
		gap: var(--space-3);
	}

	pre {
		flex: 1 1 18rem;
		min-width: 0;
		margin: 0;
		padding: var(--space-3);
		overflow-x: auto;
		background: var(--color-bg);
		user-select: all;
	}

	.error:empty {
		display: none;
	}

	.visually-hidden {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
	}
</style>
