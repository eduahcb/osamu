<script lang="ts">
	import { invalidate } from '$app/navigation';
	import { createApiKey, revokeApiKey, type ApiKey, type ApiKeyInput } from '#lib/api/api-keys.ts';
	import ConfirmDialog from '#lib/components/confirm-dialog.svelte';
	import DataTable from '#lib/components/data-table.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
	import Icon from '#lib/components/icon.svelte';
	import CliDrawer from '#lib/components/settings/cli-drawer.svelte';
	import NewApiKeyDialog from '#lib/components/settings/new-api-key-dialog.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let adding = $state(false);
	let setup = $state(false);
	let revoking = $state<ApiKey>();

	const date = new Intl.DateTimeFormat('en', { dateStyle: 'medium' });
	const day = (iso: string) => date.format(new Date(iso));

	function status(key: ApiKey) {
		if (key.revoked_at) return 'Revoked';
		if (key.expires_at && new Date(key.expires_at) <= new Date()) return 'Expired';
		return 'Active';
	}

	async function create(input: ApiKeyInput) {
		const key = await createApiKey(input);
		await invalidate('app:api-keys');
		return key;
	}
</script>

<main class="page">
	<header class="list-header">
		<h1>API keys</h1>
		<div class="actions">
			<button type="button" onclick={() => (setup = true)}>
				<Icon name="terminal" />CLI setup
			</button>
			{#if data.keys.length > 0}
				<button class="primary" onclick={() => (adding = true)}>
					<Icon name="plus" />New key
				</button>
			{/if}
		</div>
	</header>
	<p class="lead">
		Keys let the <code>osamu</code> CLI and the runner act as you. They are shown once, when created.
	</p>

	{#if data.keys.length === 0}
		<EmptyState
			icon="key"
			title="No API keys yet"
			message="Create one to sign in from the CLI or to connect a runner."
		>
			<button class="primary" onclick={() => (adding = true)}>New key</button>
		</EmptyState>
	{:else}
		<DataTable
			caption="API keys"
			columns={['Name', 'Key', 'Status', 'Expires', 'Last used', 'Actions']}
			items={data.keys}
		>
			{#snippet row(key: ApiKey)}
				<td><strong>{key.name}</strong></td>
				<td><code>osu_…{key.last4}</code></td>
				<td>{status(key)}</td>
				<td>{key.expires_at ? day(key.expires_at) : 'Never'}</td>
				<td>{key.last_used_at ? day(key.last_used_at) : 'Never'}</td>
				<td>
					{#if status(key) !== 'Revoked'}
						<button class="danger" aria-label="Revoke {key.name}" onclick={() => (revoking = key)}>
							Revoke
						</button>
					{/if}
				</td>
			{/snippet}
		</DataTable>
	{/if}
</main>

{#if setup}
	<CliDrawer onclose={() => (setup = false)} />
{/if}

{#if adding}
	<NewApiKeyDialog onclose={() => (adding = false)} oncreate={create} />
{/if}

{#if revoking}
	<ConfirmDialog
		title="Revoke API key"
		message="Anything using “{revoking.name}” stops working right away. This cannot be undone."
		action="Revoke"
		onclose={() => (revoking = undefined)}
		onconfirm={async () => {
			await revokeApiKey(revoking!.id);
			await invalidate('app:api-keys');
		}}
	/>
{/if}

<style>
	.lead {
		margin: 0 var(--px);
		color: var(--color-text-muted);
	}
</style>
