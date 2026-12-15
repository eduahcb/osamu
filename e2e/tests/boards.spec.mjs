import { api, expect, test } from './helpers.mjs';

const rows = (page) => page.getByRole('table', { name: 'Boards' }).locator('tbody tr');

test('buscar e paginar os quadros', async ({ page }) => {
	// Um prefixo só deste teste: o banco é compartilhado com os outros.
	for (let i = 1; i <= 12; i++) {
		await api('POST', '/boards', { name: `paginado ${String(i).padStart(2, '0')}` });
	}
	await api('POST', '/boards', { name: 'fora da busca' });
	const search = page.getByRole('searchbox', { name: 'Search boards' });

	await page.goto('/dashboard');
	await search.pressSequentially('PAGINADO', { delay: 40 });
	// A busca espera você parar de digitar antes de ir para a URL.
	await expect(page).toHaveURL(/q=PAGINADO/);
	await expect(rows(page)).toHaveCount(10);
	await expect(rows(page).first()).toContainText('paginado 12');
	await expect(search).toHaveValue('PAGINADO');
	await expect(search).toBeFocused();

	await page.getByRole('link', { name: 'Next' }).click();
	await expect(rows(page)).toHaveCount(2);
	await expect(page.getByText('Page 2 of 2')).toBeVisible();

	// A busca e a página estão na URL: recarregar não as perde.
	await page.reload();
	await expect(search).toHaveValue('PAGINADO');
	await expect(rows(page)).toHaveCount(2);

	await search.fill('nada disso');
	await expect(page.getByText('No board matches')).toBeVisible();
	await expect(page.getByRole('heading', { name: 'Set up your factory' })).toBeHidden();

	// Voltar ao menu limpa a busca.
	await page.getByRole('link', { name: 'Boards', exact: true }).click();
	await expect(search).toHaveValue('');
});

test('criar um quadro pela modal', async ({ page, problems }) => {
	await page.goto('/dashboard');
	const open = page.getByRole('button', { name: 'New board' });
	const dialog = page.getByRole('dialog');

	await open.click();
	await page.keyboard.press('Escape');
	await expect(dialog).toBeHidden();

	await open.click();
	await dialog.getByRole('button', { name: 'Create board' }).click();
	await expect(dialog.getByRole('alert')).toBeVisible();
	problems.length = 0; // o 400 aparece no console; é o esperado

	await dialog.getByLabel('Name').fill('da modal');
	await dialog.getByRole('button', { name: 'Create board' }).click();
	await expect(page.getByRole('heading', { name: 'da modal' })).toBeVisible();
});

test('passos na primeira vez, aviso depois', async ({ page }) => {
	// O banco é compartilhado: as respostas são simuladas para os dois estados.
	let total = 0;
	await page.route(/\/api\/boards(\?.*)?$/, (route) =>
		route.fulfill({
			json: {
				items: total ? [{ id: 1, name: 'b', created_at: '2026-01-10T12:00:00Z' }] : [],
				total,
				page: 1,
				page_size: 10
			},
			headers: { 'Access-Control-Allow-Origin': '*' }
		})
	);
	await page.route(/\/api\/(projects|agents|skills)$/, (route) =>
		route.fulfill({ json: [], headers: { 'Access-Control-Allow-Origin': '*' } })
	);
	const notice = page.getByRole('status').filter({ hasText: 'yet' });

	await page.goto('/dashboard');
	await expect(page.getByRole('heading', { name: 'Set up your factory' })).toBeVisible();
	await expect(page.getByRole('table')).toHaveCount(0);
	await expect(notice).toHaveCount(0);

	total = 1;
	await page.reload();
	await expect(page.getByRole('heading', { name: 'Boards', exact: true })).toBeVisible();
	await expect(notice).toContainText('No project yet');

	// Um aviso por vez: fechado um, vem o próximo.
	await page.getByRole('button', { name: 'Dismiss' }).click();
	await expect(notice).toContainText('No agent yet');
	await notice.getByRole('link', { name: 'Create agent' }).click();
	await expect(page.getByRole('heading', { name: 'Agents' })).toBeVisible();
});
