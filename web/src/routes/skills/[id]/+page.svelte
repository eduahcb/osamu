<script lang="ts">
	import SkillEditor from '#lib/components/library/skill-editor.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
</script>

{#key data.skill.id}
	<SkillEditor skill={data.skill} />
{/key}
