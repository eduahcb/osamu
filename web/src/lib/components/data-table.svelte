<script lang="ts" generics="Item extends { id: number }">
	import type { Snippet } from 'svelte';

	interface Props {
		/** Lido por leitores de tela como o nome da tabela. */
		caption: string;
		columns: string[];
		items: Item[];
		/** As células (<td>) de uma linha. */
		row: Snippet<[Item]>;
	}

	let { caption, columns, items, row }: Props = $props();
</script>

<div class="frame">
	<table>
		<caption>{caption}</caption>
		<thead>
			<tr>
				{#each columns as column (column)}
					<th scope="col">{column}</th>
				{/each}
			</tr>
		</thead>
		<tbody>
			{#each items as item (item.id)}
				<tr>{@render row(item)}</tr>
			{/each}
		</tbody>
	</table>
</div>

<style>
	.frame {
		margin: var(--space-4) var(--px);
		overflow-x: auto;
	}

	table {
		width: 100%;
		border-collapse: collapse;
		text-align: left;
	}

	/* some da tela, mas continua para o leitor de tela */
	caption {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}

	th,
	tbody :global(td) {
		padding: var(--space-3) var(--space-4);
		text-align: left;
		overflow-wrap: anywhere;
	}

	/* a primeira coluna é o nome: fica com o espaço que sobra */
	th:first-child {
		width: 75%;
	}

	/* datas e números não quebram no meio */
	th:not(:first-child),
	tbody :global(td:not(:first-child)) {
		white-space: nowrap;
	}

	th {
		border-bottom: var(--px) solid var(--color-border);
		color: var(--color-text-muted);
		font-size: var(--font-size-1);
		font-weight: 700;
	}

	tbody tr + tr :global(td) {
		border-top: 1px solid var(--color-border);
	}

	tbody tr:hover {
		background: var(--color-raised);
	}
</style>
