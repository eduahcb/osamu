import { expect, test } from './helpers.mjs';

test('Settings tem abas; a aba MCP mostra como ligar um assistente e o que ele pode fazer', async ({
	page,
	context
}) => {
	await context.grantPermissions(['clipboard-read', 'clipboard-write']);
	await page.goto('/settings/api-keys');
	const tabs = page.getByRole('navigation', { name: 'Settings' });
	await expect(tabs.getByRole('link', { name: 'API keys' })).toHaveAttribute(
		'aria-current',
		'page'
	);

	await tabs.getByRole('link', { name: 'MCP' }).click();
	await expect(page).toHaveURL(/\/settings\/mcp$/);
	await expect(tabs.getByRole('link', { name: 'MCP' })).toHaveAttribute('aria-current', 'page');
	await expect(page.getByRole('heading', { name: 'MCP', exact: true })).toBeVisible();

	// Os comandos não levam chave: o `osamu mcp` usa a do login.
	await expect(page.getByText('claude mcp add --scope user osamu -- osamu mcp')).toBeVisible();
	await expect(page.getByText('"mcpServers"')).toBeVisible();
	await expect(page.locator('main')).not.toContainText('osu_');
	await page.getByRole('button', { name: 'Copy: Claude Code' }).click();
	await expect(page.getByRole('button', { name: 'Copy: Claude Code' })).toContainText('Copied');
	expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(
		'claude mcp add --scope user osamu -- osamu mcp'
	);

	// A lista vem do arquivo que o servidor MCP também confere: leitura de um lado, ações do outro.
	const reading = page.getByRole('list', { name: 'Read tools' });
	const acting = page.getByRole('list', { name: 'Act tools' });
	await expect(reading).toContainText('get_card');
	await expect(acting).toContainText('move_card');
	await expect(acting).not.toContainText('get_card');
	await expect(page.locator('main')).not.toContainText('delete');

	// O item Settings do menu da conta segue marcado na aba MCP, e volta para as chaves.
	await page.getByRole('button', { name: 'Account menu' }).click();
	await expect(page.getByRole('link', { name: 'Settings' })).toHaveAttribute(
		'aria-current',
		'page'
	);
});
