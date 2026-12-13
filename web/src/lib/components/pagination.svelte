<script lang="ts">
	interface Props {
		page: number;
		pages: number;
		/** Endereço de uma página: são links, para o voltar do navegador funcionar. */
		href: (page: number) => string;
	}

	let { page, pages, href }: Props = $props();
</script>

{#if pages > 1}
	<nav aria-label="Pagination">
		{#if page > 1}
			<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- quem chama já resolve -->
			<a href={href(page - 1)}>Previous</a>
		{:else}
			<span aria-disabled="true">Previous</span>
		{/if}
		<span>Page {page} of {pages}</span>
		{#if page < pages}
			<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- quem chama já resolve -->
			<a href={href(page + 1)}>Next</a>
		{:else}
			<span aria-disabled="true">Next</span>
		{/if}
	</nav>
{/if}

<style>
	nav {
		display: flex;
		align-items: center;
		justify-content: flex-end;
		gap: var(--space-4);
		font-size: var(--font-size-1);
		font-variant-numeric: tabular-nums;
	}

	[aria-disabled='true'] {
		color: var(--color-text-muted);
		opacity: 0.6;
	}
</style>
