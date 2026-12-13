<!-- Pergunta antes de você perder o que não salvou. -->
<script lang="ts">
	import { beforeNavigate, goto } from '$app/navigation';
	import ConfirmDialog from '#lib/components/confirm-dialog.svelte';

	let { dirty }: { dirty: () => boolean } = $props();

	let pending = $state<URL>();
	let discarding = false;

	beforeNavigate(({ cancel, to, type }) => {
		if (discarding || !dirty()) return;
		cancel();
		// Fechar a aba ou recarregar: o aviso é o do próprio navegador.
		if (type !== 'leave') pending = to?.url;
	});

	async function discard() {
		discarding = true;
		// eslint-disable-next-line svelte/no-navigation-without-resolve -- é o endereço que você ia abrir
		await goto(pending!);
	}
</script>

{#if pending}
	<ConfirmDialog
		title="Discard changes?"
		message="What you wrote here has not been saved."
		action="Discard"
		onclose={() => (pending = undefined)}
		onconfirm={discard}
	/>
{/if}
