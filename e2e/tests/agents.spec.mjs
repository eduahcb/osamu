import { api, expect, test, mockHeaders } from './helpers.mjs';

const headers = mockHeaders;

test('sem agentes, a tela convida a criar o primeiro', async ({ page }) => {
	// O banco é compartilhado: as listas vazias são simuladas.
	await page.route(/\/api\/agents\/search/, (route) =>
		route.fulfill({ json: { items: [], total: 0, page: 1, page_size: 10 }, headers })
	);
	await page.route(/\/api\/skills$/, (route) => route.fulfill({ json: [], headers }));
	await page.goto('/agents');
	await expect(page.getByRole('table')).toHaveCount(0);
	await expect(page.getByRole('link', { name: 'Write a skill first' })).toBeVisible();
	await page.getByRole('link', { name: 'New agent' }).click();
	await expect(page.getByRole('heading', { name: 'New agent' })).toBeVisible();
});

test('criar, buscar, editar e remover um agente', async ({ page }) => {
	await api('POST', '/agents', { name: 'base', instructions: 'x', tools: ['read'] });
	const dialog = page.getByRole('dialog');
	const rows = page.getByRole('table', { name: 'Agents' }).locator('tbody tr');
	await page.goto('/agents');

	await page.getByRole('link', { name: 'New agent' }).click();
	await page.getByLabel('Name', { exact: true }).fill('revisora');
	await page.getByLabel('Description').fill('Lê o diff antes de você');
	await page.getByRole('textbox', { name: 'Instructions text' }).fill('Revise.');
	await page.getByRole('button', { name: 'Save' }).click();

	await page.getByRole('searchbox', { name: 'Search agents' }).fill('revisora');
	await expect(rows).toHaveCount(1);
	await expect(rows).toContainText('Lê o diff antes de você');
	await expect(rows).toContainText('v1');
	await expect(rows).toContainText('Runner default');

	await page.getByRole('link', { name: 'Edit revisora' }).click();
	// O modelo é da coluna, não do agente: o que muda a versão aqui é outro campo.
	await page.getByLabel('Description').fill('Lê o diff, agora com mais cuidado');
	await page.getByRole('button', { name: 'Save' }).click();
	await page.getByRole('searchbox', { name: 'Search agents' }).fill('revisora');
	await expect(rows).toHaveCount(1);
	await expect(rows).toContainText('v2');
	await expect(rows).toContainText('mais cuidado');

	await page.getByRole('button', { name: 'Remove revisora' }).click();
	await dialog.getByRole('button', { name: 'Remove' }).click();
	await expect(page.getByText('No agent matches')).toBeVisible();
});

test('montar o workflow de skills e reordenar', async ({ page }) => {
	for (const name of ['passo um', 'passo dois']) {
		await api('POST', '/skills', { name, description: `faz o ${name}`, body: `# Sobre o ${name}` });
	}
	const dialog = page.getByRole('dialog');
	const steps = page.getByRole('list', { name: 'Workflow' }).getByRole('listitem');
	await page.goto('/agents/new');
	await page.getByLabel('Name', { exact: true }).fill('com workflow');

	for (const name of ['passo um', 'passo dois']) {
		await page.getByRole('button', { name: 'Add skill' }).click();
		await dialog.getByRole('searchbox', { name: 'Search skills' }).fill(name);
		await dialog.getByRole('button', { name }).click();
		await dialog.getByRole('button', { name: 'Add to workflow' }).click();
	}
	await expect(steps).toHaveText([/passo um/, /passo dois/]);

	// Clicar no card abre a drawer com o preview.
	await steps.first().click();
	await expect(dialog.getByRole('heading', { name: 'Sobre o passo um' })).toBeVisible();
	await page.keyboard.press('Escape');

	// Arrastar o segundo para cima do primeiro.
	// O mouse só alcança o que está na tela.
	await steps.nth(1).scrollIntoViewIfNeeded();
	const from = await steps.nth(1).boundingBox();
	const to = await steps.nth(0).boundingBox();
	await page.mouse.move(from.x + from.width / 3, from.y + from.height / 2);
	await page.mouse.down();
	await page.mouse.move(to.x + to.width / 3, to.y + to.height / 4, { steps: 12 });
	await page.mouse.up();
	await expect(steps).toHaveText([/passo dois/, /passo um/]);

	// Pelo teclado: Espaço pega, a seta move, Espaço solta.
	await steps.first().focus();
	await page.keyboard.press('Space');
	await page.keyboard.press('ArrowDown');
	await page.keyboard.press('Space');
	await expect(steps).toHaveText([/passo um/, /passo dois/]);

	await steps.nth(1).click();
	await dialog.getByRole('button', { name: 'Remove from agent' }).click();
	await expect(steps).toHaveCount(1);

	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page.getByRole('table', { name: 'Agents' })).toBeVisible();
});
