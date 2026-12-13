import { defineConfig } from 'vitest/config';
import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';

export default defineConfig({
	plugins: [
		sveltekit({
			compilerOptions: {
				// Force runes mode for the project, except for libraries. Can be removed in svelte 6.
				runes: ({ filename }) =>
					filename.split(/[/\\]/).includes('node_modules') ? undefined : true
			},
			// SPA: uma única página de entrada, e as rotas resolvidas no navegador.
			adapter: adapter({ fallback: 'index.html' })
		})
	],
	// Porta fixa: o server só aceita as origens que conhece.
	server: { port: 5173, strictPort: true },
	test: {
		expect: { requireAssertions: true },
		// Cobertura da lógica em .ts. As telas (.svelte) são cobertas pelos testes de navegador.
		coverage: {
			include: ['src/lib/**/*.ts'],
			exclude: ['src/**/*.spec.ts', 'src/lib/types.ts', 'src/lib/index.ts'],
			reporter: ['text', 'html'],
			thresholds: { lines: 90, statements: 90, functions: 90, branches: 85 }
		},
		projects: [
			{
				extends: './vite.config.ts',
				test: {
					name: 'server',
					environment: 'node',
					include: ['src/**/*.{test,spec}.{js,ts}'],
					exclude: ['src/**/*.svelte.{test,spec}.{js,ts}']
				}
			}
		]
	}
});
