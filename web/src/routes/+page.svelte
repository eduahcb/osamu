<script lang="ts">
	import { page } from '$app/state';
	import { loginUrl } from '#lib/api/auth.ts';

	const problems: Record<string, string> = {
		login_denied: 'Google did not let you in. Try again.',
		login_expired: 'The sign-in took too long. Try again.',
		login_failed: 'Something went wrong while signing in. Try again.'
	};
	let problem = $derived(problems[page.url.searchParams.get('error') ?? '']);
</script>

<svelte:head>
	<title>Osamu: an open source product factory</title>
</svelte:head>

<main>
	<h1 class="display">Osamu</h1>
	<p>
		An open source product factory that orchestrates AI agents across the development flow: a kanban
		board where each column can have an agent.
	</p>
	{#if problem}<p class="error" role="alert">{problem}</p>{/if}
	<p class="actions">
		<!-- O login sai da tela: o navegador vai ao Google e volta pelo server. -->
		<a class="button primary" href={loginUrl()} rel="external">Sign in with Google</a>
		<a href="https://github.com/eduahcb/osamu" rel="external noopener">GitHub</a>
	</p>
</main>

<style>
	main {
		display: grid;
		justify-items: start;
		gap: var(--space-4);
		max-width: 40rem;
		margin: 0 auto;
		padding: var(--space-8) var(--space-6);
	}

	h1 {
		color: var(--color-accent);
		font-size: var(--font-size-5, 2.5rem);
	}

	p {
		margin: 0;
	}

	.error {
		color: var(--color-danger);
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-4);
	}
</style>
