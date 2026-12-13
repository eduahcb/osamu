<script lang="ts" generics="Item extends { id: number }">
	import type { Snippet } from 'svelte';
	import type { Page } from '#lib/api/page.ts';
	import DataTable from './data-table.svelte';
	import Pagination from './pagination.svelte';
	import SearchFilter from './search-filter.svelte';

	interface Props {
		/** O nome da tabela. */
		caption: string;
		/** Um item no singular, para as mensagens: "board". */
		noun: string;
		columns: string[];
		wide?: number;
		list: Page<Item>;
		/** A busca que está na URL. */
		q: string;
		/** O endereço de uma página de uma busca, já resolvido. */
		address: (q: string, page: number) => string;
		row: Snippet<[Item]>;
	}

	let { caption, noun, columns, wide, list, q, address, row }: Props = $props();

	let pages = $derived(Math.ceil(list.total / list.page_size));
</script>

<!-- A linha de filtros: os próximos entram ao lado da busca. -->
<div class="filters">
	<SearchFilter
		label="Search {caption.toLowerCase()}"
		{q}
		address={(term: string) => address(term, 1)}
	/>
</div>

{#if list.items.length > 0}
	<DataTable {caption} {columns} {wide} items={list.items} {row} />
{:else if list.total === 0}
	<p role="status">No {noun} matches “{q}”.</p>
{:else}
	<p role="status">
		Nothing on this page.
		<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- quem chama já resolve -->
		<a href={address(q, 1)}>Go to the first one</a>
	</p>
{/if}

<Pagination page={list.page} {pages} href={(n: number) => address(q, n)} />

<style>
	.filters {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-3);
		margin-bottom: var(--space-8);
	}
</style>
