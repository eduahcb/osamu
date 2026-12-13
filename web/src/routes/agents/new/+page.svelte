<script lang="ts">
	import AgentEditor from '#lib/components/library/agent-editor.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

<AgentEditor skills={data.skills} />
