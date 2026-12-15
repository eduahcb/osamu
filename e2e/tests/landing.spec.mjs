import { expect, test } from './helpers.mjs';

const loggedOut = { cookies: [], origins: [] };

test.describe('sem sessão', () => {
	test.use({ storageState: loggedOut });

	test('só a landing abre; entrar leva ao dashboard e sair volta', async ({ page, problems }) => {
		await page.goto('/dashboard');
		await expect(page).toHaveURL(/\/$/);
		await expect(page.getByRole('heading', { name: 'Osamu' })).toBeVisible();
		// Sem a barra lateral do app.
		await expect(page.getByRole('link', { name: 'Agents' })).toHaveCount(0);
		problems.length = 0; // o 401 de "quem sou eu" aparece no console; é o esperado

		await page.getByRole('link', { name: 'Sign in with Google' }).click();
		await expect(page).toHaveURL(/\/dashboard$/);
		await expect(page.getByRole('link', { name: 'Agents' })).toBeVisible();

		await page.getByRole('button', { name: 'Sign out' }).click();
		await expect(page).toHaveURL(/\/$/);
		await expect(page.getByRole('link', { name: 'Sign in with Google' })).toBeVisible();

		await page.goto('/dashboard');
		await expect(page).toHaveURL(/\/$/);
		problems.length = 0;
	});

	test('o motivo da recusa aparece na landing', async ({ page, problems }) => {
		await page.goto('/?error=login_denied');
		await expect(page.getByRole('alert')).toHaveText('Google did not let you in. Try again.');
		problems.length = 0;
	});

	test('a API recusa quem não tem sessão', async () => {
		for (const path of ['/boards', '/projects', '/agents', '/skills']) {
			const response = await fetch(`http://127.0.0.1:8081/api${path}`);
			expect(response.status, path).toBe(401);
		}
	});
});

test('com sessão, a landing leva direto ao dashboard', async ({ page }) => {
	await page.goto('/');
	await expect(page).toHaveURL(/\/dashboard$/);
});

test('sessão que acaba no meio do uso volta para a landing', async ({ page, problems }) => {
	await page.goto('/dashboard');
	await expect(page.getByRole('link', { name: 'Agents' })).toBeVisible();

	await page.context().clearCookies();
	await page.getByRole('link', { name: 'Agents' }).click();
	await expect(page).toHaveURL(/\/$/);
	problems.length = 0;
});
