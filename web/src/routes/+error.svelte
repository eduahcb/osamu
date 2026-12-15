<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
</script>

<main>
	<p class="error">{page.status}: {page.error?.message}</p>
	<p>Is the server running? Try <code>make dev</code>.</p>
	<a href={resolve('/dashboard')}>Back to boards</a>
</main>

<style>
	main {
		padding: var(--space-8) var(--space-6);
	}
</style>
