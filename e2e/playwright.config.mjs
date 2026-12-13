// Testes de navegador com tudo real (server, runner, banco, git), menos o modelo.
// Usam portas e um banco próprios, então não mexem no seu ambiente de desenvolvimento.
import { defineConfig } from '@playwright/test';

export default defineConfig({
	testDir: './tests',
	// Há um runner por vez, então um teste por vez.
	workers: 1,
	timeout: 60_000,
	use: {
		baseURL: 'http://127.0.0.1:5199',
		// Localmente usa o Chrome instalado; no CI, o Chromium do Playwright.
		channel: process.env.CI ? undefined : 'chrome',
		screenshot: 'only-on-failure'
	},
	webServer: [
		{ command: 'node fake-model.mjs', url: 'http://127.0.0.1:5198/health' },
		{ command: 'node start-server.mjs', url: 'http://127.0.0.1:8081/api/boards', timeout: 180_000 },
		{
			command:
				'pnpm --filter web build && pnpm --filter web exec vite preview --host 127.0.0.1 --port 5199 --strictPort',
			env: { API_URL: 'http://127.0.0.1:8081' },
			url: 'http://127.0.0.1:5199',
			timeout: 180_000
		}
	]
});
