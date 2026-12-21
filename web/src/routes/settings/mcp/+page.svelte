<script lang="ts">
	import CopyBlock from '#lib/components/settings/copy-block.svelte';
	import { connectSnippets, groupTools } from '#lib/mcp.ts';

	const snippets = connectSnippets();
	const groups = [
		['Read', 'Only look at things.', groupTools().read],
		['Act', 'Change something. The assistant asks you before it does.', groupTools().action]
	] as const;
</script>

<main class="page">
	<header class="list-header">
		<h1>MCP</h1>
	</header>
	<p class="lead">
		Lets an AI assistant such as Claude Code or Cursor work on your boards: read a card, move it,
		follow a run and review it. It acts as you, with the key from <code>osamu login</code>, so
		install the CLI first (see <strong>CLI setup</strong> in API keys).
	</p>

	<section aria-labelledby="connect-title">
		<h2 id="connect-title">Connect an assistant</h2>
		<ul class="snippets">
			{#each snippets as snippet (snippet.title)}
				<li class="frame">
					<h3>{snippet.title}</h3>
					<p>{snippet.detail}</p>
					<CopyBlock label={snippet.title} text={snippet.text} />
				</li>
			{/each}
		</ul>
	</section>

	<section aria-labelledby="tools-title">
		<h2 id="tools-title">What it can do</h2>
		<p class="lead">
			Boards, columns and projects can be given by name or id. Deleting things and configuring
			boards, agents and models stay in this app.
		</p>
		{#each groups as [title, detail, tools] (title)}
			<h3>{title}</h3>
			<p class="lead">{detail}</p>
			<ul class="tools" aria-label="{title} tools">
				{#each tools as tool (tool.name)}
					<li>
						<code>{tool.name}</code>
						<span>{tool.description}</span>
					</li>
				{/each}
			</ul>
		{/each}
	</section>
</main>

<style>
	.lead {
		margin: 0 0 var(--space-4);
		color: var(--color-text-muted);
	}

	section {
		margin-top: var(--space-8);
	}

	h2,
	h3 {
		margin: 0 0 var(--space-3);
	}

	ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.snippets {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(min(26rem, 100%), 1fr));
		gap: var(--space-6);
	}

	.snippets li {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		min-width: 0;
		align-content: start;
		gap: var(--space-3);
		padding: var(--space-4);
	}

	.snippets p {
		margin: 0;
		color: var(--color-text-muted);
	}

	.tools {
		display: grid;
		gap: var(--space-2);
		margin-bottom: var(--space-6);
	}

	.tools li {
		display: grid;
		grid-template-columns: minmax(10rem, 14rem) minmax(0, 1fr);
		gap: var(--space-4);
		align-items: baseline;
	}

	@media (width < 40rem) {
		.tools li {
			grid-template-columns: minmax(0, 1fr);
			gap: var(--space-1);
		}
	}
</style>
