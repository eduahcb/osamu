import { api, expect, test } from './helpers.mjs';

const headers = { 'Access-Control-Allow-Origin': '*' };

test('sem repositórios, a tela leva à integração', async ({ page }) => {
	// O banco é compartilhado: a lista vazia é simulada.
	await page.route(/\/api\/repositories\/search/, (route) =>
		route.fulfill({ json: { items: [], total: 0, page: 1, page_size: 10 }, headers })
	);
	await page.goto('/repositories');
	await expect(page.getByRole('table')).toHaveCount(0);

	// Adicionar uma pasta continua possível.
	await page.getByRole('button', { name: 'Or add a local folder' }).click();
	await expect(page.getByRole('dialog', { name: 'Add repository' })).toBeVisible();
	await page.keyboard.press('Escape');

	await page.getByRole('link', { name: 'Connect GitHub' }).click();
	await expect(page.getByRole('heading', { name: 'Integrations' })).toBeVisible();
});

test('adicionar, buscar e remover um repositório', async ({ page, problems }) => {
	await api('POST', '/repositories', { name: 'primeiro', path: '/tmp/osamu-tela/um' });
	const dialog = page.getByRole('dialog');
	const rows = page.getByRole('table', { name: 'Repositories' }).locator('tbody tr');
	await page.goto('/repositories');

	await page.getByRole('button', { name: 'Add repository' }).click();
	await dialog.getByRole('button', { name: 'Add repository' }).click();
	await expect(dialog.getByRole('alert')).toContainText('Name is required');
	await dialog.getByLabel('Name').fill('segundo');
	await dialog.getByLabel('Path').fill('/tmp/osamu-tela/dois');
	await dialog.getByRole('button', { name: 'Add repository' }).click();
	await expect(dialog).toBeHidden();

	// A busca vale para o nome e para a pasta.
	await page.getByRole('searchbox', { name: 'Search repositories' }).fill('tela/dois');
	await expect(page).toHaveURL(/q=tela/);
	await expect(rows).toHaveCount(1);
	await expect(rows).toContainText('segundo');

	await page.getByRole('button', { name: 'Remove segundo' }).click();
	await dialog.getByRole('button', { name: 'Cancel' }).click();
	await expect(rows).toHaveCount(1);
	await page.getByRole('button', { name: 'Remove segundo' }).click();
	await dialog.getByRole('button', { name: 'Remove' }).click();
	await expect(dialog).toBeHidden();
	await expect(page.getByText('No repository matches')).toBeVisible();
	problems.length = 0;
});
