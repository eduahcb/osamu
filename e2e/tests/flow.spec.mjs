import { execFileSync } from 'node:child_process';
import { api, expect, test } from './helpers.mjs';

async function board(name, columns) {
	const created = await api('POST', '/boards', { name });
	const ids = {};
	for (const column of columns) {
		ids[column] = (await api('POST', `/boards/${created.id}/columns`, { name: column })).id;
	}
	return { id: created.id, ids };
}

const agent = (name, tools) =>
	api('POST', '/agents', { name, instructions: name, model: '', tools, skill_ids: [] });

test('plano com aprovação e avanço automático', async ({ page, project, startRunner }) => {
	await agent('planejador', ['read']);
	await agent('dev', ['read', 'edit']);
	const { id } = await board('fluxo', ['To Do', 'Doing', 'Review']);
	const column = (name) => page.locator(`section[aria-label="${name}"]`);
	const dialog = page.getByRole('dialog');

	await page.goto(`/boards/${id}`);
	await expect(page.getByText('No runner connected')).toBeVisible();

	for (const [name, who, produces, advance] of [
		['To Do', 'planejador', 'Plano', 'approval'],
		['Doing', 'dev', '', 'auto']
	]) {
		await page.getByRole('button', { name: `Configure ${name}` }).click();
		await expect(dialog.getByText('Choose an agent')).toBeVisible();
		await dialog.getByRole('combobox', { name: /^Agent/ }).selectOption({ label: who });
		if (produces) await dialog.getByLabel('Produces').fill(produces);
		await dialog.getByLabel('When the agent finishes').selectOption(advance);
		await dialog.getByRole('button', { name: 'Save' }).click();
		await expect(dialog).toBeHidden();
	}

	await startRunner();
	// A modal começa na primeira coluna; fechar com texto digitado pergunta antes.
	await page.getByRole('button', { name: 'New card' }).click();
	await expect(dialog.getByLabel('Column')).toHaveValue(/\d+/);
	await expect(dialog.getByText('planejador starts as soon as you create it.')).toBeVisible();
	await dialog.getByLabel('Title').fill('rascunho');
	await page.keyboard.press('Escape');
	await page.getByRole('button', { name: 'Discard' }).click();
	await expect(dialog).toBeHidden();

	// A descrição vira preview, e o duplo clique volta a editar.
	await page.getByRole('button', { name: 'New card' }).click();
	await dialog.getByLabel('Title').fill('divisao');
	await dialog.getByLabel('Description text').fill('## Objetivo');
	await dialog.getByRole('button', { name: 'Done editing Description' }).click();
	await expect(dialog.getByRole('heading', { name: 'Objetivo' })).toBeVisible();
	await dialog.getByRole('heading', { name: 'Objetivo' }).dblclick();
	await expect(dialog.getByLabel('Description text')).toBeFocused();
	await dialog.getByLabel('Project').selectOption({ label: project.name });
	await dialog.getByRole('button', { name: 'Create card' }).click();
	await expect(column('To Do').getByText('Awaiting approval')).toBeVisible();

	// O documento abre formatado, e o HTML injetado pelo modelo não executa.
	await column('To Do').getByRole('button', { name: 'Open' }).click();
	await expect(dialog.getByRole('heading', { name: 'Plano' })).toBeVisible();
	await expect(dialog.locator('img')).toHaveCount(0);
	expect(await page.evaluate(() => window.__xss)).toBeUndefined();

	await dialog.getByRole('button', { name: 'Request changes' }).click();
	await dialog.getByLabel('What should change?').fill('mais detalhe');
	await dialog.getByRole('button', { name: 'Send and run again' }).click();
	await expect(dialog.getByText('Com mais DETALHE.')).toBeVisible();

	await dialog.getByRole('button', { name: 'Edit' }).click();
	await dialog.getByLabel('Plano', { exact: true }).fill('# Plano\n\nMeu texto.');
	await dialog.getByRole('button', { name: 'Save' }).click();
	await expect(dialog.getByText('edited by you')).toBeVisible();

	await dialog.getByRole('button', { name: 'Approve' }).click();
	await expect(column('Review').getByText('divisao')).toBeVisible();
	await expect(column('Review').getByText('Success')).toBeVisible();
	// Três execuções de duas respostas cada: 7200 tokens, 6000 de entrada.
	await expect(column('Review').getByText('7.2K tokens')).toBeVisible();
	await expect(dialog.getByText('7,200 tokens (6,000 in · 1,200 out)')).toBeVisible();

	await dialog.getByRole('tab', { name: 'Log' }).click();
	await expect(
		dialog.getByRole('list', { name: 'Tokens by run' }).getByRole('listitem')
	).toHaveCount(3);
	await expect(dialog.getByText('tool call write_file feito.md')).toBeVisible();
});

test('cancelar uma execução', async ({ page, project, startRunner }) => {
	const dev = await agent('lentidao', ['read']);
	const { id, ids } = await board('cancelar', ['Doing']);
	await api('PUT', `/columns/${ids.Doing}/agent`, {
		agent_id: dev.id,
		produces: '',
		advance: 'manual'
	});
	await startRunner();
	await api('POST', `/columns/${ids.Doing}/cards`, {
		title: 'card lento',
		project_id: project.id
	});

	await page.goto(`/boards/${id}`);
	await expect(page.getByText('Running…')).toBeVisible();
	await page.getByRole('button', { name: 'Open' }).click();
	const dialog = page.getByRole('dialog');
	await expect(dialog.getByRole('button', { name: 'Save' })).toBeDisabled();
	const actions = dialog.getByRole('button', { name: 'Card actions' });
	const remove = dialog.getByRole('button', { name: 'Delete card' });
	await actions.click();
	await expect(remove).toBeDisabled();
	await actions.click();
	await dialog.getByRole('button', { name: 'Cancel run' }).click();
	await expect(dialog.getByText('Canceled')).toBeVisible();

	// Fechar com mudança por salvar pergunta antes; Esc no menu fecha só o menu.
	const card = page.getByRole('dialog', { name: /^Card #/ });
	await dialog.getByLabel('Title').fill('outro nome');
	await dialog.getByRole('button', { name: 'Cancel', exact: true }).click();
	const discard = page.getByRole('dialog', { name: 'Discard changes?' });
	await discard.getByRole('button', { name: 'Cancel' }).click();
	await expect(card).toBeVisible();
	await actions.click();
	await page.keyboard.press('Escape');
	await expect(remove).toBeHidden();
	await expect(card).toBeVisible();
	await page.keyboard.press('Escape');
	await discard.getByRole('button', { name: 'Discard' }).click();
	await expect(card).toBeHidden();

	// Apagar fica no menu e pede confirmação.
	await page.getByRole('button', { name: 'Open' }).click();
	await actions.click();
	await remove.click();
	const confirm = page.getByRole('dialog', { name: 'Delete card?' });
	await confirm.getByRole('button', { name: 'Delete' }).click();
	await expect(page.getByRole('dialog')).toHaveCount(0);
	await expect(page.getByText('card lento')).toHaveCount(0);
});

test('reordenar colunas', async ({ page }) => {
	const { id } = await board('ordem', ['Doing', 'Review', 'To Do']);
	const names = () =>
		page
			.getByLabel('Column name', { exact: true })
			.evaluateAll((inputs) => inputs.map((input) => input.value));

	await page.goto(`/boards/${id}`);
	await expect(page.getByRole('button', { name: 'Move Doing left' })).toBeDisabled();
	await page.getByRole('button', { name: 'Move To Do left' }).click();
	await expect.poll(names).toEqual(['Doing', 'To Do', 'Review']);
	await page.getByRole('button', { name: 'Move Doing right' }).click();
	await expect.poll(names).toEqual(['To Do', 'Doing', 'Review']);

	// A ordem é do server: continua depois de recarregar.
	await page.reload();
	await expect.poll(names).toEqual(['To Do', 'Doing', 'Review']);
});

test('abrir o pull request do card', async ({ page, project, startRunner }) => {
	const dev = await agent('publicador', ['read', 'edit']);
	const { id, ids } = await board('publicar', ['Doing']);
	await api('PUT', `/columns/${ids.Doing}/agent`, {
		agent_id: dev.id,
		produces: '',
		advance: 'manual'
	});
	await startRunner();
	const card = await api('POST', `/columns/${ids.Doing}/cards`, {
		title: 'publicar',
		project_id: project.id
	});
	const branches = () =>
		execFileSync('git', ['-C', project.origin, 'branch', '--list', 'osamu/*']).toString().trim();

	await page.goto(`/boards/${id}`);
	await expect(page.getByText('Success')).toBeVisible();
	// Terminar o trabalho não publica nada: só o botão publica.
	expect(branches()).toBe('');

	await page.getByRole('button', { name: 'Open' }).click();
	const dialog = page.getByRole('dialog');
	await dialog.getByRole('tab', { name: 'Pull request' }).click();
	await dialog.getByRole('button', { name: 'Open pull request' }).click();
	await expect(dialog.getByRole('link', { name: 'View pull request' })).toHaveAttribute(
		'href',
		'https://github.example/pull/1'
	);
	await dialog.getByRole('button', { name: 'Close' }).click();
	await expect(page.getByRole('link', { name: 'Open pull request' })).toHaveAttribute(
		'href',
		'https://github.example/pull/1'
	);
	expect(branches()).toBe(`osamu/card-${card.id}`);
});

test('o modelo é da coluna: o mesmo agente, um modelo em cada board', async ({
	page,
	project,
	startRunner
}) => {
	const dev = await agent('mesmo-agente', ['read']);
	const first = await board('modelo um', ['Doing']);
	const second = await board('modelo dois', ['Doing']);
	const dialog = page.getByRole('dialog');

	// Sem runner conectado, o campo aceita o nome digitado e diz por quê.
	await page.goto(`/boards/${first.id}`);
	await page.getByRole('button', { name: 'Configure Doing' }).click();
	await dialog.getByRole('combobox', { name: /^Agent/ }).selectOption({ label: dev.name });
	await expect(dialog.getByLabel('Model')).toHaveAttribute('placeholder', 'Runner default');
	// Sem runner conectado, a lista não oferece o "Refresh list".
	await dialog.getByLabel('Model').click();
	await expect(dialog.getByRole('option', { name: 'Refresh list' })).toHaveCount(0);
	// Se um teste anterior já conectou um runner, mostra a última lista; senão, pede o nome.
	await expect(dialog.getByText(/No runner (is connected|has connected yet)/)).toBeVisible();
	await dialog.getByRole('button', { name: 'Cancel' }).click();

	// Com o runner, a lista do provedor aparece; o modelo fica na coluna de cada board.
	await startRunner();
	const { default: provider } = await api('GET', '/runner/models');
	for (const [{ id }, model] of [
		[first, 'forte'],
		[second, '']
	]) {
		await page.goto(`/boards/${id}`);
		await page.getByRole('button', { name: 'Configure Doing' }).click();
		await dialog.getByRole('combobox', { name: /^Agent/ }).selectOption({ label: dev.name });
		await expect(dialog.getByText('2 models from the runner')).toBeVisible();
		await dialog.getByLabel('Model').fill(model);
		await dialog.getByRole('button', { name: 'Save' }).click();
		await expect(dialog).toBeHidden();
	}
	await page.goto(`/boards/${first.id}`);
	await expect(
		page.getByRole('button', { name: /^Configure Doing/ }).getByText('forte', { exact: true })
	).toBeVisible();
	await page.goto(`/boards/${second.id}`);
	await expect(
		page
			.getByRole('button', { name: /^Configure Doing/ })
			.getByText('Runner default', { exact: true })
	).toBeVisible();

	// Com um modelo escolhido, abrir a lista mostra todas as opções, com a atual marcada; digitar filtra.
	await page.goto(`/boards/${first.id}`);
	await page.getByRole('button', { name: 'Configure Doing' }).click();
	const field = dialog.getByRole('combobox', { name: 'Model' });
	const list = dialog.getByRole('listbox', { name: 'Model' });
	const refresh = list.getByRole('option', { name: /^(Refresh list|Asking the runner)/ });
	const options = list.getByRole('option').filter({ hasNotText: /^(Refresh list|Asking)/ });
	await expect(field).toHaveValue('forte');
	await field.click();
	await expect(options).toHaveText(['falso', 'forte']);
	await expect(options.filter({ hasText: 'forte' })).toHaveAttribute('aria-selected', 'true');
	await expect(refresh).toHaveText('Refresh list'); // o último item da lista
	await field.press('Escape'); // fecha só a lista, não o diálogo
	await expect(options).toHaveCount(0);
	await expect(dialog).toBeVisible();
	await field.press('ArrowDown'); // abre de novo, com a opção atual em foco
	await field.press('ArrowDown'); // o "Refresh list" também se alcança pelo teclado
	await field.press('ArrowDown'); // dá a volta, para a primeira
	await field.press('Enter'); // escolhe a opção em foco, sem enviar o formulário
	await expect(field).toHaveValue(`${provider} › falso`);
	await expect(dialog).toBeVisible();
	await field.fill('for');
	await expect(options).toHaveText([/forte/]);
	await options.first().click();
	await expect(field).toHaveValue(`${provider} › forte`);
	await field.fill('inventado'); // um nome fora da lista também vale
	await expect(options).toHaveCount(0);
	await dialog.getByRole('button', { name: 'Cancel' }).click();
	await page.goto(`/boards/${second.id}`);

	// Um modelo fora da lista é avisado, e "Refresh list" (no fim da lista) pede a lista de novo.
	await page.getByRole('button', { name: 'Configure Doing' }).click();
	await dialog.getByLabel('Model').fill('inventado');
	await expect(dialog.getByText('"inventado" is not in any provider list')).toBeVisible();
	await refresh.click();
	await expect(refresh).toHaveText('Refresh list');
	await dialog.getByRole('button', { name: 'Cancel' }).click();

	// Escolher da lista guarda provedor e modelo: o resumo da coluna mostra `provedor › modelo`.
	await page.getByRole('button', { name: 'Configure Doing' }).click();
	await dialog.getByLabel('Model').click();
	await expect(list.getByText(`${provider} (default)`)).toBeVisible();
	await options.filter({ hasText: 'falso' }).click();
	await dialog.getByRole('button', { name: 'Save' }).click();
	await expect(dialog).toBeHidden();
	await expect(
		page.getByRole('button', { name: /^Configure Doing/ }).getByText(`${provider} › falso`)
	).toBeVisible();
	await api('PUT', `/columns/${second.ids.Doing}/agent`, {
		agent_id: dev.id,
		produces: '',
		advance: 'manual',
		provider: '',
		model: ''
	});

	// A execução usa o modelo da coluna do board, e o log diz qual foi (o padrão do runner, se vazio).
	for (const [{ id, ids }, shown] of [
		[first, 'forte'],
		[second, 'falso']
	]) {
		const card = await api('POST', `/columns/${ids.Doing}/cards`, {
			title: `card ${shown}`,
			project_id: project.id
		});
		await page.goto(`/boards/${id}`);
		await page.getByRole('button', { name: 'Open' }).click();
		await dialog.getByRole('tab', { name: 'Log' }).click();
		await expect(dialog.getByText(`Model ${provider} › ${shown}`)).toBeVisible();
		await page.keyboard.press('Escape');
		expect(card.id).toBeGreaterThan(0);
	}
});
