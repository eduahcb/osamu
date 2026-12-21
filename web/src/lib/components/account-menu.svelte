<script lang="ts">
	import { afterNavigate, goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { logout, type User } from '#lib/api/auth.ts';
	import Icon from './icon.svelte';

	let { user }: { user: User } = $props();

	let open = $state(false);

	// A foto vem do Google e pode faltar ou falhar: aí fica o ícone.
	let brokenImage = $state('');
	let photo = $derived(user.image !== '' && user.image !== brokenImage);

	async function signOut() {
		await logout();
		await goto(resolve('/'), { invalidateAll: true });
	}
	let root: HTMLDivElement;
	let trigger: HTMLButtonElement;

	const links = [
		['/projects', 'Projects', 'project'],
		['/integrations', 'Integrations', 'integration'],
		['/settings/api-keys', 'Settings', 'settings']
	] as const;
	// Settings tem abas: qualquer uma delas deixa o item marcado.
	const current = (path: string) => page.url.pathname.startsWith('/' + path.split('/')[1]);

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

<div class="account" bind:this={root}>
	<button
		type="button"
		class="icon trigger"
		class:current={links.some(([path]) => current(path))}
		aria-label="Account menu"
		aria-expanded={open}
		aria-controls="account-menu"
		bind:this={trigger}
		onclick={() => (open = !open)}
	>
		<span class="avatar">
			{#if photo}
				<!-- no-referrer: o Google às vezes recusa a foto quando ela vem com Referer -->
				<img
					src={user.image}
					alt=""
					referrerpolicy="no-referrer"
					onerror={() => (brokenImage = user.image)}
				/>
			{:else}
				<Icon name="user" size={20} />
			{/if}
		</span>
		<span class="name">{user.name}</span>
	</button>

	{#if open}
		<div id="account-menu" class="frame menu">
			<div class="who">
				<strong title={user.name}>{user.name}</strong>
				<span title={user.email}>{user.email}</span>
			</div>
			<hr />
			{#each links as [path, label, icon] (path)}
				<a href={resolve(path)} aria-current={current(path) ? 'page' : undefined}>
					<Icon name={icon} />{label}
				</a>
			{/each}
			<button type="button" class="icon" onclick={toggleTheme}>
				<Icon name={light ? 'moon' : 'sun'} />{light ? 'Dark theme' : 'Light theme'}
			</button>
			<hr />
			<button type="button" class="icon" onclick={signOut}><Icon name="logout" />Sign out</button>
		</div>
	{/if}
</div>

<style>
	.account {
		position: relative;
		justify-self: stretch;
		min-width: 0;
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
		flex: none;
		align-items: center;
		justify-content: center;
		width: 1.75rem;
		height: 1.75rem;
		overflow: hidden;
		background: var(--color-raised);
	}

	.avatar img {
		width: 100%;
		height: 100%;
		object-fit: cover;
	}

	/* o nome quebra em até duas linhas; passou disso, vira reticências */
	.name {
		display: -webkit-box;
		min-width: 0;
		overflow: hidden;
		overflow-wrap: anywhere;
		line-height: 1.2;
		text-align: left;
		white-space: normal;
		-webkit-box-orient: vertical;
		-webkit-line-clamp: 2;
		line-clamp: 2;
	}

	/* uma linha para cada: o que não couber vira "…", e o texto inteiro fica no title */
	.who {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		padding: var(--space-2);
	}

	.who strong,
	.who span {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.who span {
		color: var(--color-text-muted);
		font-size: var(--font-size-1);
	}

	hr {
		width: 100%;
		margin: var(--space-1) 0;
		border: 0;
		border-top: var(--px) solid var(--color-surface);
	}

	.menu {
		--frame: var(--color-raised);
		position: absolute;
		bottom: calc(100% + var(--space-2));
		left: var(--px);
		z-index: 10;
		display: grid;
		gap: var(--space-1);
		/* cresce até caber o e-mail, até um teto */
		width: max-content;
		min-width: 12rem;
		max-width: min(22rem, calc(100vw - 2rem));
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
		/* o nome fica no cabeçalho do menu */
		.name {
			display: none;
		}

		.trigger {
			width: auto;
		}

		.menu {
			top: calc(100% + var(--space-2));
			bottom: auto;
		}
	}
</style>
