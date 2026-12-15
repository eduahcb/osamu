import { expect, test } from './helpers.mjs';

test('Settings leva às chaves; a chave aparece uma vez, vale na API e para de valer ao revogar', async ({
	page
}) => {
	await page.goto('/dashboard');
	await page.getByRole('button', { name: 'Account menu' }).click();
	await page.getByRole('link', { name: 'Settings' }).click();
	await expect(page).toHaveURL(/\/settings\/api-keys$/);
	await expect(page.getByRole('heading', { name: 'API keys', exact: true })).toBeVisible();
	await expect(page.getByText('No API keys yet')).toBeVisible();

	await page.getByRole('button', { name: 'New key' }).click();
	const dialog = page.getByRole('dialog', { name: 'New API key' });
	await dialog.getByRole('button', { name: 'Create key' }).click();
	await expect(dialog.getByRole('alert')).toHaveText('Name is required');

	await dialog.getByLabel('Name').fill('laptop');
	await expect(dialog.getByLabel('Expires')).toHaveValue('90');
	await dialog.getByRole('button', { name: 'Create key' }).click();

	// A chave inteira aparece agora e em nenhum outro lugar.
	const secret = (await dialog.getByTestId('new-key').textContent()) ?? '';
	expect(secret).toMatch(/^osu_[\w-]{43}$/);
	await dialog.getByRole('button', { name: 'Done' }).click();

	const row = page.getByRole('row', { name: /laptop/ });
	await expect(row).toContainText(`osu_…${secret.slice(-4)}`);
	await expect(row).toContainText('Active');
	await expect(page.getByText(secret)).toHaveCount(0);
	await page.reload();
	await expect(page.getByText(secret)).toHaveCount(0);

	const api = (key) =>
		fetch('http://127.0.0.1:8081/api/me', {
			headers: { Authorization: `Bearer ${key}` }
		});
	expect((await api(secret)).status).toBe(200);

	await page.getByRole('button', { name: 'Revoke laptop' }).click();
	await page
		.getByRole('dialog', { name: 'Revoke API key' })
		.getByRole('button', { name: 'Revoke' })
		.click();
	await expect(row).toContainText('Revoked');
	await expect(page.getByRole('button', { name: 'Revoke laptop' })).toHaveCount(0);
	expect((await api(secret)).status).toBe(401);
});

test('CLI setup: os comandos usam os endereços reais, copiam e a drawer fecha com o teclado', async ({
	page,
	context
}) => {
	await context.grantPermissions(['clipboard-read', 'clipboard-write']);
	await page.goto('/settings/api-keys');
	const opener = page.getByRole('button', { name: 'CLI setup' });
	await opener.click();
	const drawer = page.getByRole('dialog', { name: 'CLI setup' });
	await expect(drawer).toBeVisible();

	// A tela e o server de verdade, sem chave de API em lugar nenhum.
	await expect(drawer).toContainText('curl -fsSL http://127.0.0.1:8081/install.sh | sh');
	await expect(drawer).toContainText('osamu login --server http://127.0.0.1:8081');
	await expect(drawer).toContainText('osamu project add');
	await expect(drawer).not.toContainText('osu_');

	await drawer.getByRole('button', { name: 'Copy command: Install' }).click();
	await expect(drawer.getByRole('button', { name: 'Copy command: Install' })).toContainText(
		'Copied'
	);
	expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(
		'curl -fsSL http://127.0.0.1:8081/install.sh | sh'
	);

	// Os downloads vêm do server, e só os arquivos que ele tem (o e2e tem o desta máquina).
	const links = drawer.getByRole('link', { name: /macOS|Linux/ });
	await expect(links).toHaveCount(1);
	await expect(links.first()).toHaveAttribute(
		'href',
		/^http:\/\/127\.0\.0\.1:8081\/downloads\/osamu_(darwin|linux)_(amd64|arm64)\.tar\.gz$/
	);
	await expect(drawer.getByRole('link', { name: 'checksums.txt' })).toHaveAttribute(
		'href',
		'http://127.0.0.1:8081/downloads/checksums.txt'
	);

	// Clicar dentro do painel não fecha; Esc fecha e o foco volta ao botão.
	await drawer.getByRole('heading', { name: 'CLI setup' }).click();
	await expect(drawer).toBeVisible();
	await page.keyboard.press('Escape');
	await expect(drawer).toBeHidden();
	await expect(opener).toBeFocused();

	// Clicar no fundo escuro também fecha.
	await opener.click();
	await page.mouse.click(20, 300);
	await expect(drawer).toBeHidden();
});
