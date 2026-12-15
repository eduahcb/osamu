<script lang="ts">
	import { API_URL } from '$app/env/public';
	import { getCli } from '#lib/api/cli.ts';
	import { checksumsUrl, installSteps, toDownloads } from '#lib/cli-install.ts';
	import Icon from '#lib/components/icon.svelte';

	let { onclose }: { onclose: () => void } = $props();

	// Tudo vem do server: o install.sh, os arquivos e os endereços dos comandos.
	const steps = installSteps(API_URL);
	const listing = getCli();

	let copied = $state<number>();
	let error = $state('');

	// O showModal prende o foco, fecha com Esc e devolve o foco ao botão que abriu.
	function open(dialog: HTMLDialogElement) {
		dialog.showModal();
	}

	async function copy(index: number) {
		error = '';
		try {
			await navigator.clipboard.writeText(steps[index].command);
			copied = index;
		} catch {
			copied = undefined;
			error = 'Could not copy. Select the command and copy it by hand.';
		}
	}

	// Clicar no fundo escuro, fora do painel, também fecha. O próprio <dialog> é o painel,
	// então "fora" é pela posição do clique, e não pelo alvo.
	function backdrop(event: MouseEvent) {
		const box = (event.currentTarget as HTMLDialogElement).getBoundingClientRect();
		const inside =
			event.clientX >= box.left &&
			event.clientX <= box.right &&
			event.clientY >= box.top &&
			event.clientY <= box.bottom;
		if (!inside) onclose();
	}
</script>

<dialog class="drawer" {@attach open} {onclose} onclick={backdrop} aria-labelledby="cli-title">
	<header>
		<h2 id="cli-title"><Icon name="terminal" size={20} />CLI setup</h2>
		<button type="button" class="icon" aria-label="Close" onclick={onclose}>
			<Icon name="close" />
		</button>
	</header>

	<p class="lead">Install <code>osamu</code> once and use it from any terminal.</p>

	<ol>
		{#each steps as step, index (step.title)}
			<li>
				<h3>{index + 1}. {step.title}</h3>
				<p>{step.detail}</p>
				<div class="command">
					<code>{step.command}</code>
					<button type="button" aria-label="Copy command: {step.title}" onclick={() => copy(index)}>
						<Icon name={copied === index ? 'check' : 'copy'} />{copied === index
							? 'Copied'
							: 'Copy'}
					</button>
				</div>
			</li>
		{/each}
	</ol>

	<p class="error" role="alert">{error}</p>
	<span class="visually-hidden" role="status">
		{copied === undefined ? '' : `Copied: ${steps[copied].title}`}
	</span>

	<section aria-labelledby="downloads-title">
		<h3 id="downloads-title">Downloads</h3>
		{#await listing}
			<p>Loading…</p>
		{:then cli}
			{@const downloads = toDownloads(cli, API_URL)}
			{#if downloads.length === 0}
				<p>This server has no CLI builds. Ask whoever runs it to set up the downloads folder.</p>
			{:else}
				<p>
					Prefer not to pipe a script? Download the file for your system, extract it and put <code>
						osamu
					</code> in your PATH.
				</p>
				<ul>
					{#each downloads as item (item.file)}
						<li>
							<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- arquivo do server, não uma rota da tela -->
							<a href={item.href}><Icon name="download" />{item.label}</a>
							<small>{item.file} · {item.size}</small>
						</li>
					{/each}
				</ul>
				{#if cli.checksums}
					<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- arquivo do server, não uma rota da tela -->
					<p><a href={checksumsUrl(API_URL)}>checksums.txt</a> has the SHA-256 of each file.</p>
				{/if}
			{/if}
		{:catch}
			<p class="error" role="alert">Could not load the downloads.</p>
		{/await}
	</section>
</dialog>

<style>
	.drawer {
		position: fixed;
		inset: 0 0 0 auto;
		box-sizing: border-box;
		width: min(32rem, 100vw);
		height: 100dvh;
		max-height: none;
		margin: 0;
		padding: var(--space-6);
		overflow-y: auto;
		border: 0;
		border-left: var(--px) solid var(--color-border);
		background: var(--color-surface);
		color: var(--color-text);
	}

	.drawer::backdrop {
		background: rgb(0 0 0 / 65%);
	}

	header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-4);
	}

	h2,
	h3 {
		display: flex;
		align-items: center;
		gap: var(--space-3);
		margin: 0;
	}

	.lead,
	li p,
	section p {
		margin: var(--space-2) 0;
		color: var(--color-text-muted);
	}

	ol,
	ul {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-6);
		margin: var(--space-6) 0;
		padding: 0;
		list-style: none;
	}

	ul {
		gap: var(--space-3);
		margin: var(--space-3) 0;
	}

	li {
		min-width: 0;
	}

	ul li {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		justify-content: space-between;
		gap: var(--space-2);
	}

	ul a {
		display: inline-flex;
		align-items: center;
		gap: var(--space-2);
	}

	.command {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-3);
	}

	.command code {
		flex: 1 1 14rem;
		min-width: 0;
		padding: var(--space-3);
		overflow-wrap: anywhere;
		white-space: pre-wrap;
		user-select: all;
	}

	.error:empty {
		display: none;
	}

	.visually-hidden {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
	}
</style>
