<script lang="ts">
	import { page } from '$app/state';
	import AppShell from '#lib/components/app-shell.svelte';
	import '@fontsource/chivo/400.css';
	import '@fontsource/chivo/700.css';
	import '@fontsource/pixelify-sans/500.css';
	import '@fontsource/pixelify-sans/700.css';
	import '@fontsource/silkscreen/400.css';
	import '#lib/styles/tokens.css';
	import '#lib/styles/base.css';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
</script>

<svelte:head>
	<title>Osamu</title>
</svelte:head>

<!-- A landing é pública e não tem a barra lateral nem fala com o server. -->
{#if page.url.pathname === '/'}
	{@render children()}
{:else}
	<AppShell>{@render children()}</AppShell>
{/if}
