<!-- Único lugar que transforma markdown em HTML. -->
<script lang="ts">
	import DOMPurify from 'dompurify';
	import { marked } from 'marked';

	let { source }: { source: string } = $props();

	// O texto vem do modelo, que leu arquivos de um repositório: nunca vai para a
	// página sem passar pelo DOMPurify. Imagens saem para não buscar nada de fora.
	let html = $derived(
		DOMPurify.sanitize(marked.parse(source, { async: false }), {
			FORBID_TAGS: ['img', 'style', 'form', 'input']
		})
	);
</script>

<div class="markdown">
	<!-- eslint-disable-next-line svelte/no-at-html-tags -- sanitizado acima -->
	{@html html}
</div>

<style>
	.markdown {
		overflow-wrap: anywhere;
	}

	.markdown :global(pre) {
		overflow-x: auto;
		padding: var(--space-2);
		border: 1px solid var(--color-border);
		border-radius: var(--radius-1);
	}
</style>
