import { writeFileSync } from 'node:fs';
import { expect, test } from './helpers.mjs';

test('cadastrar skill e agente', async ({ page, problems }, testInfo) => {
	const skillFile = testInfo.outputPath('SKILL.md');
	const reference = testInfo.outputPath('modelo.md');
	writeFileSync(skillFile, '---\nname: planejar\ndescription: Como planejar\n---\n# Passos\n');
	writeFileSync(reference, '# Modelo\n');
	const dialog = page.getByRole('dialog');

	await page.goto('/skills');
	await page.getByRole('button', { name: 'New skill' }).click();
	await dialog.getByLabel('Import SKILL.md').setInputFiles(skillFile);
	await expect(dialog.getByLabel('Name', { exact: true })).toHaveValue('planejar');
	await dialog.getByLabel('Import files').setInputFiles(reference);
	await dialog.getByRole('button', { name: 'Save' }).click();
	await expect(dialog).toBeHidden();
	await expect(page.getByText('Como planejar')).toBeVisible();

	await page.getByRole('link', { name: 'Agents' }).click();
	await page.getByRole('button', { name: 'New agent' }).click();
	await dialog.getByLabel('Name').fill('arquiteto');
	await dialog.getByLabel('Add skill').selectOption({ label: 'planejar' });
	await dialog.getByRole('button', { name: 'Save' }).click();
	await expect(dialog).toBeHidden();

	await page.getByRole('link', { name: 'Skills' }).click();
	await page.getByRole('button', { name: 'Remove planejar' }).click();
	await expect(page.getByRole('alert')).toContainText('used by arquiteto');
	// A recusa (409) aparece no console do navegador; é o esperado aqui.
	problems.length = 0;
});

test('tema escuro por padrão, e o claro fica salvo', async ({ page }) => {
	const theme = () => page.evaluate(() => getComputedStyle(document.documentElement).colorScheme);

	// Mesmo com o sistema no claro, o padrão é o escuro.
	await page.emulateMedia({ colorScheme: 'light' });
	await page.goto('/');
	expect(await theme()).toBe('dark');

	await page.getByRole('button', { name: 'Light theme' }).click();
	expect(await theme()).toBe('light');
	await page.reload();
	await expect(page.getByRole('button', { name: 'Dark theme' })).toBeVisible();
	expect(await theme()).toBe('light');
});
