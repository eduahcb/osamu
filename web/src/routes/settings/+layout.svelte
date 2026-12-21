<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	const tabs = [
		['/settings/api-keys', 'API keys'],
		['/settings/mcp', 'MCP']
	] as const;
</script>

<nav class="tabs" aria-label="Settings">
	{#each tabs as [path, name] (path)}
		<a href={resolve(path)} aria-current={page.url.pathname.startsWith(path) ? 'page' : undefined}>
			{name}
		</a>
	{/each}
</nav>

{@render children()}

<style>
	.tabs {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1);
		padding: var(--space-6) var(--space-8) 0;
	}

	a {
		padding: var(--space-2) var(--space-4);
		color: var(--color-text-muted);
		font-weight: 500;
		text-decoration: none;
	}

	a[aria-current='page'] {
		background: var(--color-accent);
		color: var(--color-on-accent);
	}
</style>
