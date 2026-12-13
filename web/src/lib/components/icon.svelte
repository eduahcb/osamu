<script lang="ts">
	import { icons, type IconName } from '#lib/icons.ts';

	let { name, size = 16 }: { name: IconName; size?: number } = $props();
</script>

<!-- eslint-disable-next-line svelte/no-at-html-tags -- arquivo estático do pacote -->
<span aria-hidden="true" style:--size="{size}px">{@html icons[name]}</span>

<style>
	span {
		display: inline-flex;
		flex: none;
	}

	span :global(svg) {
		width: var(--size);
		height: var(--size);
		shape-rendering: crispEdges;
	}
</style>
