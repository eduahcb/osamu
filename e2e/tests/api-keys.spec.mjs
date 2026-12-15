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
