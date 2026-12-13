import { api, expect, test } from './helpers.mjs';

const headers = { 'Access-Control-Allow-Origin': '*' };

test('sem skills, a tela convida a escrever a primeira', async ({ page }) => {
	// O banco é compartilhado: a lista vazia é simulada.
	await page.route(/\/api\/skills\/search/, (route) =>
		route.fulfill({ json: { items: [], total: 0, page: 1, page_size: 10 }, headers })
	);
	await page.goto('/skills');
	await expect(page.getByRole('table')).toHaveCount(0);
	await page.getByRole('link', { name: 'New skill' }).click();
	await expect(page.getByRole('heading', { name: 'New skill' })).toBeVisible();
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

test('editar uma skill na própria página', async ({ page }) => {
	await api('POST', '/skills', {
		name: 'editável',
		description: 'd',
		body: '# Antes',
		references: [{ name: 'modelo.md', content: '# Modelo' }]
	});
	await page.goto('/skills?q=edit%C3%A1vel');
	await page.getByRole('link', { name: 'Edit editável' }).click();
	const content = page.getByRole('region', { name: 'SKILL.md', exact: true });
	const source = content.getByRole('textbox');
	await expect(content.getByRole('heading', { name: 'Antes' })).toBeVisible();

	// Duplo clique mostra o texto cru; Cancel desfaz.
	await content.getByRole('heading', { name: 'Antes' }).dblclick();
	await source.fill('# Descartado');
	await content.getByRole('button', { name: 'Cancel editing SKILL.md' }).click();
	await expect(content.getByRole('heading', { name: 'Antes' })).toBeVisible();

	await content.getByRole('button', { name: 'Edit SKILL.md' }).click();
	await source.fill('# Depois');
	await content.getByRole('button', { name: 'Done editing SKILL.md' }).click();
	await expect(content.getByRole('heading', { name: 'Depois' })).toBeVisible();

	// Cada arquivo é um bloco igual, que começa fechado; Cancel devolve também o nome.
	const reference = page.getByRole('region', { name: 'modelo.md' });
	await expect(reference.getByRole('heading', { name: 'Modelo' })).toBeHidden();
	await reference.getByRole('button', { name: 'modelo.md', exact: true }).click();
	await expect(reference.getByRole('heading', { name: 'Modelo' })).toBeVisible();
	await reference.getByRole('button', { name: 'Edit modelo.md' }).click();
	await page.getByLabel('File name').fill('outro.md');
	await page.getByRole('button', { name: 'Cancel editing outro.md' }).click();
	await expect(reference.getByRole('button', { name: 'modelo.md', exact: true })).toBeVisible();

	// Sair sem salvar pede confirmação.
	await page.getByRole('link', { name: 'Skills', exact: true }).first().click();
	const dialog = page.getByRole('dialog', { name: 'Discard changes?' });
	await dialog.getByRole('button', { name: 'Cancel' }).click();
	await expect(content.getByRole('heading', { name: 'Depois' })).toBeVisible();

	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page.getByRole('table', { name: 'Skills' })).toBeVisible();
	await page.goto('/skills?q=edit%C3%A1vel');
	await expect(page.getByRole('table')).toContainText('v2');
});
