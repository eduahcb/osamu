import { expect, mockHeaders, test } from './helpers.mjs';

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

		await page.getByRole('button', { name: 'Account menu' }).click();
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

test('o avatar mostra a foto do Google, e o menu diz quem é e tem o Sign out', async ({ page }) => {
	await page.goto('/dashboard');
	const menu = page.getByRole('button', { name: 'Account menu' });
	const photo = menu.locator('img');
	await expect(photo).toBeVisible();
	expect(await photo.evaluate((img) => img.naturalWidth)).toBeGreaterThan(0);
	await expect(menu).toContainText('Pessoa E2E');

	await menu.click();
	const popup = page.locator('#account-menu');
	await expect(popup).toContainText('Pessoa E2E');
	await expect(popup).toContainText('e2e@example.com');
	await expect(popup.getByRole('button', { name: 'Sign out' })).toBeVisible();
	// Não há mais um Sign out solto fora do menu.
	await page.keyboard.press('Escape');
	await expect(page.getByRole('button', { name: 'Sign out' })).toHaveCount(0);
});

test('sem a foto, o avatar volta para o ícone', async ({ page, problems }) => {
	await page.route('**/avatar.png', (route) => route.abort());
	await page.goto('/dashboard');
	const menu = page.getByRole('button', { name: 'Account menu' });
	await expect(menu).toContainText('Pessoa E2E');
	await expect(menu.locator('img')).toHaveCount(0);
	await expect(menu.locator('svg')).toBeVisible();
	problems.length = 0; // a imagem recusada aparece no console; é o esperado
});

test('um nome longo não passa da barra lateral', async ({ page, problems }) => {
	const image = 'http://127.0.0.1:5197/avatar.png';
	await page.route(/\/api\/me$/, (route) =>
		route.fulfill({
			json: { id: 1, name: 'Maria Fernanda de Albuquerque Cavalcanti Neto', email: 'm@example.com', image },
			headers: mockHeaders
		})
	);
	await page.goto('/dashboard');
	const trigger = await page.getByRole('button', { name: 'Account menu' }).boundingBox();
	const sidebar = await page.locator('header').first().boundingBox();
	// O botão fica dentro da barra, com a folga do padding, e não encosta na linha.
	expect(trigger.x + trigger.width).toBeLessThanOrEqual(sidebar.x + sidebar.width - 8);
	problems.length = 0;
});

test('no cabeçalho do menu, o e-mail cabe inteiro ou termina em reticências', async ({
	page,
	problems
}) => {
	const cases = [
		{ email: 'dev_eduardo@hotmail.com', truncated: false },
		{
			email: 'maria.fernanda.albuquerque.cavalcanti.neto@empresa-exemplo.com.br',
			truncated: true
		}
	];
	for (const { email, truncated } of cases) {
		await page.route(/\/api\/me$/, (route) =>
			route.fulfill({
				json: { id: 1, name: 'Eduardo Henrique', email, image: 'http://127.0.0.1:5197/avatar.png' },
				headers: mockHeaders
			})
		);
		await page.goto('/dashboard');
		await page.getByRole('button', { name: 'Account menu' }).click();
		const line = page.locator('#account-menu .who span');
		// O texto inteiro está sempre à mão, no title.
		await expect(line).toHaveAttribute('title', email);
		// Curto: aparece inteiro. Longo: não cabe e é cortado (o CSS põe o "…").
		const clipped = await line.evaluate((el) => el.scrollWidth > el.clientWidth);
		expect(clipped, email).toBe(truncated);
		const box = await page.locator('#account-menu').boundingBox();
		expect(box.x).toBeGreaterThanOrEqual(0);
		expect(box.x + box.width).toBeLessThanOrEqual(page.viewportSize().width);
		await page.unroute(/\/api\/me$/);
	}
	problems.length = 0;
});
