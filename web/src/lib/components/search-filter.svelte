<script lang="ts">
	import { afterNavigate, goto } from '$app/navigation';
	import { untrack } from 'svelte';

	interface Props {
		/** O nome do campo, também usado como dica dentro dele. */
		label: string;
		/** A busca que está na URL. */
		q: string;
		/** O endereço da primeira página de uma busca, já resolvido. */
		address: (q: string) => string;
	}

	let { label, q, address }: Props = $props();

	// O campo segue o que você digita; só a navegação de fora (voltar, menu) o troca.
	let term = $state(untrack(() => q));
	afterNavigate(({ type }) => {
		if (type === 'goto') return;
		// Você foi para outro lugar: uma busca ainda pendente não pode desfazer isso.
		clearTimeout(waiting);
		term = q;
	});

	let waiting: ReturnType<typeof setTimeout> | undefined;
	$effect(() => () => clearTimeout(waiting));

	function search(delay: number) {
		clearTimeout(waiting);
		waiting = setTimeout(() => {
			// eslint-disable-next-line svelte/no-navigation-without-resolve -- quem chama já resolve
			void goto(address(term.trim()), { replace: true, reset: false });
		}, delay);
	}
</script>

<form
	role="search"
	onsubmit={(event) => {
		event.preventDefault();
		search(0);
	}}
>
	<input
		type="search"
		placeholder={label}
		aria-label={label}
		bind:value={term}
		oninput={() => search(250)}
	/>
</form>

<style>
	form {
		flex: 0 1 22rem;
	}
</style>
