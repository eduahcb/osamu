<script lang="ts">
	import { resolve } from '$app/paths';
	import favicon from '#lib/assets/favicon.svg';
	import '#lib/styles/tokens.css';
	import '#lib/styles/base.css';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
	<title>Osamu</title>
</svelte:head>

<nav>
	<a href={resolve('/')}>Boards</a>
	<a href={resolve('/repositories')}>Repositories</a>
	<a href={resolve('/skills')}>Skills</a>
	<a href={resolve('/agents')}>Agents</a>
</nav>

{@render children()}

<style>
	nav {
		display: flex;
		gap: var(--space-4);
		padding: var(--space-3) var(--space-4);
		border-bottom: 1px solid var(--color-border);
	}
</style>
