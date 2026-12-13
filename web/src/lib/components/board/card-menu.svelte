<!-- O que se faz com o card inteiro, guardado nos três pontos. -->
<script lang="ts">
	import Icon from '#lib/components/icon.svelte';

	let { busy, ondelete }: { busy: boolean; ondelete: () => void } = $props();

	let open = $state(false);
	let root: HTMLDivElement;
	let trigger: HTMLButtonElement;

	// Fecha ao clicar ou tabular para fora.
	function outside(event: Event) {
		if (open && !root.contains(event.target as Node)) open = false;
	}

	// Esc fecha só o menu; sem o preventDefault ele fecharia o card junto.
	function keydown(event: KeyboardEvent) {
		if (!open || event.key !== 'Escape') return;
		event.preventDefault();
		open = false;
		trigger.focus();
	}
</script>

<svelte:window onpointerdown={outside} onfocusin={outside} />

<div class="more" role="presentation" bind:this={root} onkeydown={keydown}>
	<button
		type="button"
		class="icon"
		aria-label="Card actions"
		aria-expanded={open}
		bind:this={trigger}
		onclick={() => (open = !open)}
	>
		<Icon name="more" size={24} />
	</button>
	{#if open}
		<div class="frame menu">
			<button
				type="button"
				class="icon danger"
				disabled={busy}
				onclick={() => {
					open = false;
					ondelete();
				}}
			>
				<Icon name="trash" />Delete card
			</button>
		</div>
	{/if}
</div>

<style>
	.more {
		position: relative;
	}

	.menu {
		--frame: var(--color-raised);
		position: absolute;
		top: calc(100% + var(--space-1));
		right: 0;
		z-index: 10;
		padding: var(--space-2);
		background: var(--color-raised);
		white-space: nowrap;
	}

	.menu button {
		gap: var(--space-3);
		white-space: nowrap;
	}
</style>
