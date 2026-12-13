<script lang="ts">
	import type { Snippet } from 'svelte';
	import Icon from '#lib/components/icon.svelte';
	import type { IconName } from '#lib/icons.ts';

	interface Props {
		icon: IconName;
		title: string;
		message: string;
		/** A ação principal e, se houver, a alternativa. */
		children: Snippet;
	}

	let { icon, title, message, children }: Props = $props();
</script>

<section class="frame">
	<Icon name={icon} size={48} />
	<h2>{title}</h2>
	<p>{message}</p>
	{@render children()}
</section>

<style>
	section {
		display: grid;
		justify-items: center;
		gap: var(--space-4);
		max-width: 34rem;
		margin: var(--space-8) auto;
		padding: var(--space-8) var(--space-6);
		text-align: center;
	}

	h2,
	p {
		margin: 0;
	}
</style>
