import { expect, test } from './helpers.mjs';

test('a landing é pública e leva ao dashboard', async ({ page }) => {
	await page.goto('/');
	await expect(page.getByRole('heading', { name: 'Osamu' })).toBeVisible();
	// Sem a barra lateral do app.
	await expect(page.getByRole('link', { name: 'Agents' })).toHaveCount(0);

	await page.getByRole('link', { name: 'Open dashboard' }).click();
	await expect(page).toHaveURL(/\/dashboard$/);
	await expect(page.getByRole('link', { name: 'Agents' })).toBeVisible();
});
