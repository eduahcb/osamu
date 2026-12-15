<script lang="ts">
	import * as v from 'valibot';
	import { ApiKeyInputSchema, type ApiKeyInput, type CreatedApiKey } from '#lib/api/api-keys.ts';
	import Icon from '#lib/components/icon.svelte';

	interface Props {
		onclose: () => void;
		/** Rejeita se o server recusar; o diálogo continua aberto. */
		oncreate: (input: ApiKeyInput) => Promise<CreatedApiKey>;
	}

	let { onclose, oncreate }: Props = $props();

	const expirations = [
		['90', '90 days'],
		['30', '30 days'],
		['365', '1 year'],
		['never', 'Never']
	] as const;

	let name = $state('');
	let expiration = $state<string>('90');
	let error = $state('');
	let created = $state<CreatedApiKey>();
	let copied = $state(false);

	function open(dialog: HTMLDialogElement) {
		dialog.showModal();
	}

	async function create(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		const input = v.safeParse(ApiKeyInputSchema, {
			name,
			expires_in_days: expiration === 'never' ? null : Number(expiration)
		});
		if (!input.success) {
			error = input.issues[0].message;
			return;
		}
		try {
			created = await oncreate(input.output);
		} catch (cause) {
			error = cause instanceof Error ? cause.message : String(cause);
		}
	}

	async function copy() {
		try {
			await navigator.clipboard.writeText(created!.key);
			copied = true;
		} catch {
			error = 'Could not copy. Select the key and copy it by hand.';
		}
	}
</script>

<dialog class="modal" {@attach open} {onclose} aria-label="New API key">
	{#if created}
		<div class="form">
			<h2>Copy your key</h2>
			<p>This is the only time it is shown. Store it somewhere safe.</p>
			<code class="secret" data-testid="new-key">{created.key}</code>
			{#if error}<p class="error" role="alert">{error}</p>{/if}
			<div class="actions">
				<button type="button" onclick={copy}>
					<Icon name={copied ? 'check' : 'copy'} />{copied ? 'Copied' : 'Copy'}
				</button>
				<button type="button" class="primary" onclick={onclose}>Done</button>
			</div>
		</div>
	{:else}
		<form onsubmit={create} novalidate>
			<h2>New API key</h2>
			<label>Name <input bind:value={name} placeholder="laptop" /></label>
			<label>
				Expires
				<select bind:value={expiration}>
					{#each expirations as [value, label] (value)}
						<option {value}>{label}</option>
					{/each}
				</select>
			</label>
			{#if error}<p class="error" role="alert">{error}</p>{/if}
			<div class="actions">
				<button type="button" onclick={onclose}>Cancel</button>
				<button class="primary">Create key</button>
			</div>
		</form>
	{/if}
</dialog>

<style>
	.form {
		display: grid;
		gap: var(--space-4);
	}

	.secret {
		display: block;
		padding: var(--space-3);
		overflow-wrap: anywhere;
		user-select: all;
	}
</style>
