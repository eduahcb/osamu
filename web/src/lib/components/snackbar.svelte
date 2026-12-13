<!-- Aviso no canto da tela. Não some sozinho e não tira o foco de onde você está. -->
<script lang="ts">
	import type { Snippet } from 'svelte';
	import Icon from '#lib/components/icon.svelte';

	interface Props {
		message: string | undefined;
		/** O link ou botão que resolve o aviso. */
		action?: Snippet;
		ondismiss: () => void;
	}

	let { message, action, ondismiss }: Props = $props();
</script>

<!-- A região existe sempre: assim o leitor de tela anuncia o que entrar nela. -->
<div class="region" role="status">
	{#if message}
		<div class="snackbar frame">
			<Icon name="warning" size={20} />
			<p>{message}</p>
			{@render action?.()}
			<button type="button" class="icon" aria-label="Dismiss" onclick={ondismiss}>
				<Icon name="close" />
			</button>
		</div>
	{/if}
</div>

<style>
	.region {
		position: fixed;
		right: var(--space-6);
		bottom: var(--space-6);
		left: var(--space-6);
		display: flex;
		justify-content: flex-end;
		pointer-events: none;
	}

	.snackbar {
		--frame: var(--color-border-strong);
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-3);
		max-width: 34rem;
		padding: var(--space-3) var(--space-4);
		background: var(--color-raised);
		font-size: var(--font-size-1);
		pointer-events: auto;
	}

	p {
		flex: 1;
		min-width: 12rem;
		margin: 0;
	}
</style>
