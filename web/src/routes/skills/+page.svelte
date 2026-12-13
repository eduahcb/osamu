<script lang="ts">
	import { invalidate } from '$app/navigation';
	import { resolve } from '$app/paths';
	import * as skillsApi from '#lib/api/skills.ts';
	import ConfirmDialog from '#lib/components/confirm-dialog.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
	import Icon from '#lib/components/icon.svelte';
	import PagedList from '#lib/components/paged-list.svelte';
	import { listQuery } from '#lib/list-query.ts';
	import type { Skill } from '#lib/types.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let removing = $state<Skill>();

	const date = new Intl.DateTimeFormat('en', { dateStyle: 'medium' });
	const address = (q: string, page: number) => resolve('/skills') + listQuery(q, page);
	async function remove(id: number) {
		await skillsApi.deleteSkill(id);
		await invalidate('app:skills');
	}
</script>

<main class="page">
	<header class="list-header">
		<h1>Skills</h1>
		{#if data.hasSkills}
			<a class="button primary" href={resolve('/skills/new')}><Icon name="plus" />New skill</a>
		{/if}
	</header>

	{#if !data.hasSkills}
		<EmptyState
			icon="skill"
			title="No skills yet"
			message="A skill is the step-by-step of one task, with its reference material."
		>
			<a class="button primary" href={resolve('/skills/new')}><Icon name="plus" />New skill</a>
		</EmptyState>
	{:else}
		<PagedList
			caption="Skills"
			noun="skill"
			columns={['Name', 'Version', 'Created', 'Actions']}
			list={data.skills}
			q={data.q}
			{address}
		>
			{#snippet row(skill: Skill)}
				<td>
					<div class="summary">
						<strong>{skill.name}</strong>
						<small title={skill.description}>{skill.description}</small>
					</div>
				</td>
				<td>v{skill.version}</td>
				<td><time datetime={skill.created_at}>{date.format(new Date(skill.created_at))}</time></td>
				<td class="nowrap">
					<a
						class="button"
						href={resolve('/skills/[id]', { id: String(skill.id) })}
						aria-label="Edit {skill.name}"
					>
						Edit
					</a>
					<button
						class="danger"
						onclick={() => (removing = skill)}
						aria-label="Remove {skill.name}"
					>
						Remove
					</button>
				</td>
			{/snippet}
		</PagedList>
	{/if}
</main>

{#if removing}
	<ConfirmDialog
		title="Remove skill"
		message="“{removing.name}” and its versions are deleted."
		action="Remove"
		onclose={() => (removing = undefined)}
		onconfirm={() => remove(removing!.id)}
	/>
{/if}
