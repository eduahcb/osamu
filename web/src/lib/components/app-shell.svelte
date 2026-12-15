<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { logout, type User } from '#lib/api/auth.ts';
	import { streamState } from '#lib/api/runs.ts';
	import Icon from '#lib/components/icon.svelte';
	import WorkspaceMenu from '#lib/components/workspace-menu.svelte';
	import type { Snippet } from 'svelte';

	let { children, user }: { children: Snippet; user: User } = $props();

	async function signOut() {
		await logout();
		await goto(resolve('/'), { invalidateAll: true });
	}

	// undefined até o server responder.
	let runner = $state<boolean>();
	$effect(() => streamState((state) => (runner = state.runner_connected)));

	const links = [
		['/dashboard', 'Boards', 'board'],
		['/agents', 'Agents', 'agent'],
		['/skills', 'Skills', 'skill']
	] as const;
	const current = (path: string) =>
		path === '/dashboard'
			? page.url.pathname === '/dashboard' || page.url.pathname.startsWith('/boards')
			: page.url.pathname.startsWith(path);
</script>

<div class="shell">
	<header>
		<a class="logo display" href={resolve('/dashboard')}>Osamu</a>
		<nav>
			{#each links as [path, label, icon] (path)}
				<a href={resolve(path)} aria-current={current(path) ? 'page' : undefined}>
					<Icon name={icon} size={20} />{label}
				</a>
			{/each}
		</nav>
		<div class="footer">
			<WorkspaceMenu />
			<button type="button" class="icon signout" onclick={signOut} title={user.email}>
				<Icon name="logout" />Sign out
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

	.signout {
		color: var(--color-text-muted);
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
