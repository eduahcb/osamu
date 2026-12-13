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

	/* o que você escreveu se lê em fonte comum; a pixelada é da interface */
	.markdown :global(:is(h1, h2, h3, h4, h5, h6)) {
		font-family: var(--font-body);
		font-variant-ligatures: normal;
		letter-spacing: normal;
	}

	.markdown :global(pre) {
		overflow-x: auto;
		padding: var(--space-2);
		background: var(--color-raised);
	}
</style>
