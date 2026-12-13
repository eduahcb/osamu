import { api, expect, test } from './helpers.mjs';

const headers = { 'Access-Control-Allow-Origin': '*' };

test('sem agentes, a tela convida a criar o primeiro', async ({ page }) => {
	// O banco é compartilhado: as listas vazias são simuladas.
	await page.route(/\/api\/agents\/search/, (route) =>
		route.fulfill({ json: { items: [], total: 0, page: 1, page_size: 10 }, headers })
	);
	await page.route(/\/api\/skills$/, (route) => route.fulfill({ json: [], headers }));
	await page.goto('/agents');
	await expect(page.getByRole('table')).toHaveCount(0);
	await expect(page.getByRole('link', { name: 'Write a skill first' })).toBeVisible();
	await page.getByRole('button', { name: 'New agent' }).click();
	await expect(page.getByRole('dialog')).toBeVisible();
});

test('criar, buscar, editar e remover um agente', async ({ page }) => {
	await api('POST', '/agents', { name: 'base', instructions: 'x', tools: ['read'] });
	const dialog = page.getByRole('dialog');
	const rows = page.getByRole('table', { name: 'Agents' }).locator('tbody tr');
	await page.goto('/agents');

	await page.getByRole('button', { name: 'New agent' }).click();
	await dialog.getByLabel('Name').fill('revisora');
	await dialog.getByLabel('Description').fill('Lê o diff antes de você');
	await dialog.getByLabel('Instructions').fill('Revise.');
	await dialog.getByRole('button', { name: 'Save' }).click();
	await expect(dialog).toBeHidden();

	await page.getByRole('searchbox', { name: 'Search agents' }).fill('revisora');
	await expect(rows).toHaveCount(1);
	await expect(rows).toContainText('Lê o diff antes de você');
	await expect(rows).toContainText('v1');
	await expect(rows).toContainText('Runner default');

	await page.getByRole('button', { name: 'Edit revisora' }).click();
	await dialog.getByLabel('Model', { exact: true }).fill('modelo-x');
	await dialog.getByRole('button', { name: 'Save' }).click();
	await expect(rows).toContainText('v2');
	await expect(rows).toContainText('modelo-x');

	await page.getByRole('button', { name: 'Remove revisora' }).click();
	await dialog.getByRole('button', { name: 'Remove' }).click();
	await expect(page.getByText('No agent matches')).toBeVisible();
});
