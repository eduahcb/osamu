<script lang="ts">
	import Icon from '#lib/components/icon.svelte';
	import type { IconName } from '#lib/components/icon.svelte';

	// Só a tela, por enquanto: nenhuma delas conecta de verdade.
	const integrations: { name: string; icon: IconName; description: string }[] = [
		{
			name: 'GitHub',
			icon: 'github',
			description: 'Pick repositories from your account instead of typing local paths.'
		}
	];
</script>

<main class="page">
	<h1>Integrations</h1>

	<ul>
		{#each integrations as integration (integration.name)}
			<li class="frame">
				<h2><Icon name={integration.icon} size={24} />{integration.name}</h2>
				<p>{integration.description}</p>
				<small>Not connected · Coming soon</small>
				<button class="primary" disabled aria-label="Connect {integration.name}">Connect</button>
			</li>
		{/each}
	</ul>
</main>

<style>
	ul {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(min(18rem, 100%), 1fr));
		gap: var(--space-6);
		margin: var(--space-8) var(--px);
		padding: 0;
		list-style: none;
	}

	li {
		display: grid;
		align-content: start;
		justify-items: start;
		gap: var(--space-3);
		padding: var(--space-4);
	}

	h2 {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		margin: 0;
	}

	p {
		margin: 0;
	}
</style>
