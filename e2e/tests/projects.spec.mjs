import { api, expect, test, mockHeaders } from './helpers.mjs';

const headers = mockHeaders;

test('sem projetos, a tela leva à integração', async ({ page }) => {
	// O banco é compartilhado: a lista vazia é simulada.
	await page.route(/\/api\/projects\/search/, (route) =>
		route.fulfill({ json: { items: [], total: 0, page: 1, page_size: 10 }, headers })
	);
	await page.goto('/projects');
	await expect(page.getByRole('table')).toHaveCount(0);

	// Adicionar pela URL continua possível.
	await page.getByRole('button', { name: 'Or add a repository URL' }).click();
	await expect(page.getByRole('dialog', { name: 'Add project' })).toBeVisible();
	await page.keyboard.press('Escape');

	await page.getByRole('link', { name: 'Connect GitHub' }).click();
	await expect(page.getByRole('heading', { name: 'Integrations' })).toBeVisible();
});

test('adicionar, buscar e remover um projeto', async ({ page, problems }) => {
	await api('POST', '/projects', { origin: 'git@github.com:osamu-tela/primeiro.git' });
	const dialog = page.getByRole('dialog');
	const rows = page.getByRole('table', { name: 'Projects' }).locator('tbody tr');
	await page.goto('/projects');

	await page.getByRole('button', { name: 'Add project' }).click();
	await dialog.getByRole('button', { name: 'Add project' }).click();
	await expect(dialog.getByRole('alert')).toContainText('Repository URL is required');
	await dialog.getByLabel('Repository URL').fill('nao-e-url');
	await dialog.getByRole('button', { name: 'Add project' }).click();
	await expect(dialog.getByRole('alert')).toContainText('not a repository URL');
	// A mesma URL em outra forma é o mesmo projeto.
	await dialog.getByLabel('Repository URL').fill('https://GitHub.com/osamu-tela/primeiro/');
	await dialog.getByRole('button', { name: 'Add project' }).click();
	await expect(dialog.getByRole('alert')).toContainText('already registered');
	await dialog.getByLabel('Repository URL').fill('https://github.com/osamu-tela/segundo.git');
	await dialog.getByRole('button', { name: 'Add project' }).click();
	await expect(dialog).toBeHidden();

	// A busca vale para o nome e para a URL; o nome vem do repositório.
	await page.getByRole('searchbox', { name: 'Search projects' }).fill('osamu-tela/segundo');
	await expect(page).toHaveURL(/q=osamu-tela/);
	await expect(rows).toHaveCount(1);
	await expect(rows).toContainText('segundo');

	await page.getByRole('button', { name: 'Remove segundo' }).click();
	await dialog.getByRole('button', { name: 'Cancel' }).click();
	await expect(rows).toHaveCount(1);
	await page.getByRole('button', { name: 'Remove segundo' }).click();
	await dialog.getByRole('button', { name: 'Remove' }).click();
	await expect(dialog).toBeHidden();
	await expect(page.getByText('No project matches')).toBeVisible();
	problems.length = 0;
});
