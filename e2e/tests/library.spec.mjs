import { writeFileSync } from 'node:fs';
import { expect, test } from './helpers.mjs';

test('cadastrar skill e agente', async ({ page, problems }, testInfo) => {
	const skillFile = testInfo.outputPath('SKILL.md');
	const reference = testInfo.outputPath('modelo.md');
	writeFileSync(skillFile, '---\nname: planejar\ndescription: Como planejar\n---\n# Passos\n');
	writeFileSync(reference, '# Modelo\n');
	const dialog = page.getByRole('dialog');

	await page.goto('/skills');
	await page.getByRole('link', { name: 'New skill' }).click();
	await page.getByLabel('Import SKILL.md').setInputFiles(skillFile);
	await expect(page.getByLabel('Name', { exact: true })).toHaveValue('planejar');
	// Importado, o conteúdo aparece como página, não como texto cru.
	await expect(page.getByRole('heading', { name: 'Passos' })).toBeVisible();
	await page.getByLabel('Import files').setInputFiles(reference);
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page.getByText('Como planejar')).toBeVisible();

	await page.getByRole('link', { name: 'Agents' }).click();
	await page.getByRole('link', { name: 'New agent' }).click();
	await page.getByLabel('Name', { exact: true }).fill('arquiteto');
	await page.getByRole('button', { name: 'Add skill' }).click();
	await dialog.getByRole('button', { name: 'planejar' }).click();
	await expect(dialog.getByRole('heading', { name: 'Passos' })).toBeVisible();
	await dialog.getByRole('button', { name: 'Add to workflow' }).click();
	await expect(page.getByRole('list', { name: 'Workflow' })).toContainText('planejar');
	await page.getByRole('button', { name: 'Save' }).click();
	await expect(page.getByRole('table', { name: 'Agents' })).toBeVisible();

	await page.getByRole('link', { name: 'Skills' }).click();
	await page.getByRole('button', { name: 'Remove planejar' }).click();
	await dialog.getByRole('button', { name: 'Remove' }).click();
	await expect(dialog.getByRole('alert')).toContainText('used by arquiteto');
	// A recusa (409) aparece no console do navegador; é o esperado aqui.
	problems.length = 0;
});

test('tema escuro por padrão, e o claro fica salvo', async ({ page }) => {
	const theme = () => page.evaluate(() => getComputedStyle(document.documentElement).colorScheme);

	// Mesmo com o sistema no claro, o padrão é o escuro.
	await page.emulateMedia({ colorScheme: 'light' });
	await page.goto('/dashboard');
	expect(await theme()).toBe('dark');

	const menu = page.getByRole('button', { name: 'Account menu' });
	await menu.click();
	await page.getByRole('button', { name: 'Light theme' }).click();
	expect(await theme()).toBe('light');
	await page.reload();
	await menu.click();
	await expect(page.getByRole('button', { name: 'Dark theme' })).toBeVisible();
	expect(await theme()).toBe('light');
});

test('projetos e integrações ficam no menu da conta', async ({ page }) => {
	await page.goto('/dashboard');
	const menu = page.getByRole('button', { name: 'Account menu' });
	const link = page.getByRole('link', { name: 'Integrations', exact: true });
	await expect(link).toBeHidden();

	await menu.click();
	await page.keyboard.press('Escape');
	await expect(link).toBeHidden();
	await expect(menu).toBeFocused();

	await menu.click();
	await link.click();
	await expect(page.getByRole('heading', { name: 'Integrations' })).toBeVisible();
	await expect(link).toBeHidden();
	await expect(page.getByRole('button', { name: 'Connect GitHub' })).toBeDisabled();
});
