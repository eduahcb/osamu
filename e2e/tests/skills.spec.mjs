import { api, expect, test } from './helpers.mjs';

const headers = { 'Access-Control-Allow-Origin': '*' };

test('sem skills, a tela convida a escrever a primeira', async ({ page }) => {
	// O banco é compartilhado: a lista vazia é simulada.
	await page.route(/\/api\/skills\/search/, (route) =>
		route.fulfill({ json: { items: [], total: 0, page: 1, page_size: 10 }, headers })
	);
	await page.goto('/skills');
	await expect(page.getByRole('table')).toHaveCount(0);
	await page.getByRole('button', { name: 'New skill' }).click();
	await expect(page.getByRole('dialog')).toBeVisible();
});

test('buscar e remover uma skill', async ({ page }) => {
	await api('POST', '/skills', { name: 'descartável', description: 'Vai embora', body: 'x' });
	const dialog = page.getByRole('dialog');
	const rows = page.getByRole('table', { name: 'Skills' }).locator('tbody tr');
	await page.goto('/skills');

	await page.getByRole('searchbox', { name: 'Search skills' }).fill('descart');
	await expect(rows).toHaveCount(1);
	await expect(rows).toContainText('Vai embora');

	await page.getByRole('button', { name: 'Remove descartável' }).click();
	await dialog.getByRole('button', { name: 'Remove' }).click();
	await expect(page.getByText('No skill matches')).toBeVisible();
});
