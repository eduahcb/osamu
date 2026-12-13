<script lang="ts">
	import { afterNavigate } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import Icon from './icon.svelte';

	let open = $state(false);
	let root: HTMLDivElement;
	let trigger: HTMLButtonElement;

	const links = [
		['/repositories', 'Repositories', 'repository'],
		['/integrations', 'Integrations', 'integration']
	] as const;
	const current = (path: string) => page.url.pathname.startsWith(path);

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

	// Fecha ao navegar, com Esc e ao clicar ou tabular para fora.
	afterNavigate(() => {
		open = false;
	});

	function outside(event: Event) {
		if (open && !root.contains(event.target as Node)) open = false;
	}

	function escape(event: KeyboardEvent) {
		if (!open || event.key !== 'Escape') return;
		open = false;
		trigger.focus();
	}
</script>

<svelte:window onpointerdown={outside} onfocusin={outside} onkeydown={escape} />

<div class="workspace" bind:this={root}>
	<button
		type="button"
		class="icon trigger"
		class:current={links.some(([path]) => current(path))}
		aria-expanded={open}
		aria-controls="workspace-menu"
		bind:this={trigger}
		onclick={() => (open = !open)}
	>
		<span class="avatar"><Icon name="user" size={20} /></span>Workspace
	</button>

	{#if open}
		<div id="workspace-menu" class="frame menu">
			{#each links as [path, label, icon] (path)}
				<a href={resolve(path)} aria-current={current(path) ? 'page' : undefined}>
					<Icon name={icon} />{label}
				</a>
			{/each}
			<button type="button" class="icon" onclick={toggleTheme}>
				<Icon name={light ? 'moon' : 'sun'} />{light ? 'Dark theme' : 'Light theme'}
			</button>
		</div>
	{/if}
</div>

<style>
	.workspace {
		position: relative;
		justify-self: stretch;
	}

	.trigger {
		width: 100%;
		justify-content: flex-start;
		color: var(--color-text-muted);
	}

	.trigger.current {
		color: var(--color-accent);
	}

	.avatar {
		display: inline-flex;
		padding: var(--space-1);
		background: var(--color-raised);
	}

	.menu {
		--frame: var(--color-raised);
		position: absolute;
		bottom: calc(100% + var(--space-2));
		left: var(--px);
		z-index: 10;
		display: grid;
		gap: var(--space-1);
		min-width: 12rem;
		margin: 0;
		padding: var(--space-2);
		background: var(--color-raised);
	}

	.menu a,
	.menu button {
		display: flex;
		justify-content: flex-start;
		align-items: center;
		gap: var(--space-3);
		padding: var(--space-2);
		color: var(--color-text);
		font-family: var(--font-display);
		font-weight: 500;
		font-variant-ligatures: none;
		letter-spacing: 0.04em;
		text-decoration: none;
		white-space: nowrap;
	}

	.menu a:hover,
	.menu button:hover:not(:disabled) {
		background: var(--color-surface);
	}

	.menu a[aria-current='page'] {
		background: var(--color-accent);
		color: var(--color-on-accent);
	}

	/* no celular o menu fica no topo da página: abre para baixo */
	@media (width < 48rem) {
		.menu {
			top: calc(100% + var(--space-2));
			bottom: auto;
		}
	}
</style>
