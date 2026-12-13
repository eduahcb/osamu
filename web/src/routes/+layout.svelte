<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import '@fontsource/chivo/400.css';
	import '@fontsource/chivo/700.css';
	import '@fontsource/pixelify-sans/500.css';
	import '@fontsource/pixelify-sans/700.css';
	import '@fontsource/silkscreen/400.css';
	import { streamState } from '#lib/api/runs.ts';
	import Icon from '#lib/components/icon.svelte';
	import '#lib/styles/tokens.css';
	import '#lib/styles/base.css';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	// undefined até o server responder.
	let runner = $state<boolean>();
	$effect(() => streamState((state) => (runner = state.runner_connected)));

	// Escuro por padrão; o claro é uma escolha sua, guardada no navegador.
	let light = $state(document.documentElement.dataset.theme === 'light');
	function toggleTheme() {
		light = !light;
		document.documentElement.dataset.theme = light ? 'light' : 'dark';
		try {
			localStorage.setItem('theme', light ? 'light' : 'dark');
		} catch {
			// sem armazenamento, a escolha vale só até recarregar
		}
	}

	const links = [
		['/', 'Boards', 'board'],
		['/repositories', 'Repositories', 'repository'],
		['/skills', 'Skills', 'skill'],
		['/agents', 'Agents', 'agent']
	] as const;
	const current = (path: string) =>
		path === '/'
			? page.url.pathname === '/' || page.url.pathname.startsWith('/boards')
			: page.url.pathname.startsWith(path);
</script>

<svelte:head>
	<title>Osamu</title>
</svelte:head>

<div class="shell">
	<header>
		<a class="logo display" href={resolve('/')}>Osamu</a>
		<nav>
			{#each links as [path, label, icon] (path)}
				<a href={resolve(path)} aria-current={current(path) ? 'page' : undefined}>
					<Icon name={icon} size={20} />{label}
				</a>
			{/each}
		</nav>
		<div class="footer">
			<button type="button" class="icon theme" onclick={toggleTheme}>
				<Icon name={light ? 'moon' : 'sun'} />{light ? 'Dark theme' : 'Light theme'}
			</button>
			{#if runner !== undefined}
				<span class="runner" class:off={!runner}>
					<Icon name={runner ? 'zap' : 'warning'} />{runner ? 'Runner connected' : 'Runner offline'}
				</span>
			{/if}
		</div>
	</header>

	<div class="content">
		{@render children()}
	</div>
</div>

<style>
	.shell {
		display: grid;
		grid-template-columns: 13rem minmax(0, 1fr);
		min-height: 100vh;
	}

	header {
		position: sticky;
		top: 0;
		display: flex;
		flex-direction: column;
		gap: var(--space-6);
		height: 100vh;
		padding: var(--space-6) var(--space-3);
		border-right: var(--px) solid var(--color-raised);
	}

	.logo {
		align-self: start;
		padding: 0 var(--space-2);
		text-decoration: none;
		color: var(--color-accent);
		font-size: var(--font-size-4);
		font-weight: 700;
	}

	nav {
		display: grid;
		gap: var(--space-1);
	}

	nav a {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		padding: var(--space-2) var(--space-3);
		color: var(--color-text-muted);
		font-family: var(--font-display);
		font-size: 1.0625rem;
		font-variant-ligatures: none;
		letter-spacing: 0.04em;
		text-decoration: none;
	}

	nav a:hover {
		color: var(--color-text);
	}

	nav a[aria-current='page'] {
		background: var(--color-accent);
		color: var(--color-on-accent);
	}

	.footer {
		display: grid;
		justify-items: start;
		gap: var(--space-3);
		margin-top: auto;
	}

	.theme {
		color: var(--color-text-muted);
		font-weight: 500;
	}

	.runner {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		padding: 0 var(--space-2);
		color: var(--color-text-muted);
		font-size: var(--font-size-1);
	}

	.off {
		color: var(--color-danger);
	}

	@media (width < 48rem) {
		.shell {
			display: block;
		}

		header {
			position: static;
			flex-direction: row;
			flex-wrap: wrap;
			align-items: center;
			gap: var(--space-3);
			height: auto;
			padding: var(--space-3);
			border-right: 0;
			border-bottom: var(--px) solid var(--color-raised);
		}

		nav {
			display: flex;
			flex-wrap: wrap;
		}

		.footer {
			display: flex;
			flex-wrap: wrap;
			align-items: center;
			margin: 0;
		}
	}
</style>
