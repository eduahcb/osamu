<script lang="ts">
	import { untrack } from 'svelte';
	import type { CardChanges } from '#lib/api/cards.ts';
	import type { Card, Repository } from '#lib/types.ts';

	interface Props {
		card: Card;
		repositories: Repository[];
		onclose: () => void;
		onsave: (changes: CardChanges) => Promise<void>;
		ondelete: () => Promise<void>;
	}

	let { card, repositories, onclose, onsave, ondelete }: Props = $props();

	// O formulário começa com os valores do card e depois segue o que você digita.
	let title = $state(untrack(() => card.title));
	let description = $state(untrack(() => card.description));
	let repositoryId = $state(untrack(() => card.repository_id));

	// showModal() dá foco preso e fechamento com Esc sem código extra.
	function open(dialog: HTMLDialogElement) {
		dialog.showModal();
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		await onsave({ title, description, repository_id: repositoryId });
		onclose();
	}

	async function remove() {
		await ondelete();
		onclose();
	}
</script>

<dialog class="modal" {@attach open} {onclose} aria-label="Edit card">
	<form onsubmit={save}>
		<label>Title <input bind:value={title} /></label>
		<label>
			Repository
			<select bind:value={repositoryId}>
				{#each repositories as repository (repository.id)}
					<option value={repository.id}>{repository.name}</option>
				{/each}
			</select>
		</label>
		<label>Description <textarea bind:value={description} rows="8"></textarea></label>
		<div class="actions">
			<button type="button" class="danger" onclick={remove}>Delete</button>
			<button type="button" onclick={onclose}>Cancel</button>
			<button class="primary">Save</button>
		</div>
	</form>
</dialog>
