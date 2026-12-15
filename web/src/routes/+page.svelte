<script lang="ts">
	import { resolve } from '$app/paths';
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
	<p class="actions">
		<!-- Troca por "Sign in with Google" quando o login existir. -->
		<a class="button primary" href={resolve('/dashboard')}>Open dashboard</a>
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

	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-4);
	}
</style>
