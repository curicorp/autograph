import { expect, test } from '@playwright/test';

test('loads Graph Settings for a newly created graph', async ({ page }) => {
	const graphName = `pw-graph-${crypto.randomUUID()}`;

	await page.goto('/');
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	const newGraphButton = page.getByRole('button', { name: 'New graph' });
	await expect(newGraphButton).toBeVisible();
	await expect(newGraphButton).toBeEnabled();
	await newGraphButton.click();

	const dialog = page.locator('dialog').first();
	await expect(dialog).toBeVisible();

	const inputs = dialog.locator('input[type="text"]');
	await inputs.nth(0).fill(graphName);
	await inputs.nth(1).fill('RonanQuigley');
	await inputs.nth(2).fill('main');
	await inputs.nth(3).fill('ci-cd');

	await dialog.getByRole('button', { name: 'Submit' }).click();
	await expect(page).toHaveURL(/\/graph\/\d+$/);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	const graphId = page.url().split('/').pop();

	if (!graphId) {
		throw new Error('Could not resolve graph id for Graph Settings test');
	}

	await page.goto(`/settings/project/${graphId}`);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	const projectInputs = page.locator('form input[type="text"]');
	await expect(projectInputs.nth(0)).toHaveValue(graphName);
	await expect(projectInputs.nth(1)).toHaveValue('RonanQuigley');
	await expect(projectInputs.nth(2)).toHaveValue('main');
	await expect(projectInputs.nth(3)).toHaveValue('ci-cd');
	await expect(page.getByRole('button', { name: 'Delete Project' })).toBeVisible();
});

test('deletes a project from Graph Settings reached via the graph context menu', async ({
	page
}) => {
	const graphName = `pw-graph-${crypto.randomUUID()}`;

	await page.goto('/');
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	await page.getByRole('button', { name: 'New graph' }).click();

	const dialog = page.locator('dialog').first();
	await expect(dialog).toBeVisible();

	const inputs = dialog.locator('input[type="text"]');
	await inputs.nth(0).fill(graphName);
	await inputs.nth(1).fill('RonanQuigley');
	await inputs.nth(2).fill('main');
	await inputs.nth(3).fill('ci-cd');

	await dialog.getByRole('button', { name: 'Submit' }).click();
	await expect(page).toHaveURL(/\/graph\/\d+$/);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	await page.click('#viewport', { button: 'right' });
	await page.getByRole('button', { name: 'Graph Settings' }).click();

	await expect(page).toHaveURL(/\/settings\/project\/\d+$/);
	await page.getByRole('button', { name: 'Delete Project' }).click();

	const confirmationDialog = page.locator('dialog');
	await expect(confirmationDialog).toBeVisible();
	await confirmationDialog.getByRole('button', { name: 'Delete' }).click();

	await expect(page).toHaveURL(/\/$/);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');
	await expect(page.getByRole('link', { name: graphName })).toHaveCount(0);
});

test('saves edited project details and keeps them after a hard refresh', async ({ page }) => {
	const graphName = `pw-graph-${crypto.randomUUID()}`;
	const renameSuffix = crypto.randomUUID();
	const renamedProject = `renamed-project-${renameSuffix}`;
	const renamedOrg = `renamed-org-${renameSuffix}`;
	const renamedBranch = `renamed-branch-${renameSuffix}`;
	const renamedRepo = `renamed-repo-${renameSuffix}`;

	await page.goto('/');
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	await page.getByRole('button', { name: 'New graph' }).click();

	const dialog = page.locator('dialog').first();
	await expect(dialog).toBeVisible();

	const inputs = dialog.locator('input[type="text"]');
	await inputs.nth(0).fill(graphName);
	await inputs.nth(1).fill('RonanQuigley');
	await inputs.nth(2).fill('main');
	await inputs.nth(3).fill('ci-cd');

	await dialog.getByRole('button', { name: 'Submit' }).click();
	await expect(page).toHaveURL(/\/graph\/\d+$/);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	await page.click('#viewport', { button: 'right' });
	await page.getByRole('button', { name: 'Graph Settings' }).click();

	await expect(page).toHaveURL(/\/settings\/project\/\d+$/);

	const projectInputs = page.locator('form input[type="text"]');
	await projectInputs.nth(0).fill(renamedProject);
	await projectInputs.nth(1).fill(renamedOrg);
	await projectInputs.nth(2).fill(renamedBranch);
	await projectInputs.nth(3).fill(renamedRepo);

	const projectCheckboxes = page.locator('form input[type="checkbox"]');
	await projectCheckboxes.nth(0).check();
	await projectCheckboxes.nth(1).check();

	const saveAlertPromise = page.waitForEvent('dialog');

	await page.getByRole('button', { name: 'Submit' }).click();

	const saveAlert = await saveAlertPromise;
	expect(saveAlert.message()).toBe('settings saved!');
	await saveAlert.accept();

	await page.reload();

	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');
	await expect(projectInputs.nth(0)).toHaveValue(renamedProject);
	await expect(projectInputs.nth(1)).toHaveValue(renamedOrg);
	await expect(projectInputs.nth(2)).toHaveValue(renamedBranch);
	await expect(projectInputs.nth(3)).toHaveValue(renamedRepo);
	await expect(projectCheckboxes.nth(0)).toBeChecked();
	await expect(projectCheckboxes.nth(1)).toBeChecked();
});

test('saves edited environment variables and keeps them after a hard refresh', async ({ page }) => {
	const graphName = `pw-graph-${crypto.randomUUID()}`;
	const envKey = `PROJECT_ENV_${crypto.randomUUID().replace(/-/g, '_').toUpperCase()}`;
	const envValue = `value-${crypto.randomUUID()}`;

	await page.goto('/');
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	await page.getByRole('button', { name: 'New graph' }).click();

	const dialog = page.locator('dialog').first();
	await expect(dialog).toBeVisible();

	const inputs = dialog.locator('input[type="text"]');
	await inputs.nth(0).fill(graphName);
	await inputs.nth(1).fill('RonanQuigley');
	await inputs.nth(2).fill('main');
	await inputs.nth(3).fill('ci-cd');

	await dialog.getByRole('button', { name: 'Submit' }).click();
	await expect(page).toHaveURL(/\/graph\/\d+$/);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	await page.click('#viewport', { button: 'right' });
	await page.getByRole('button', { name: 'Graph Settings' }).click();

	await expect(page).toHaveURL(/\/settings\/project\/\d+$/);

	await page.getByRole('button', { name: 'Add' }).click();

	const addedRow = page
		.locator('#environment-vars tbody tr')
		.filter({ has: page.getByPlaceholder('KEY') })
		.last();
	const envKeyInput = addedRow.getByPlaceholder('KEY');
	const envValueInput = addedRow.getByPlaceholder('value');

	await envKeyInput.fill(envKey);
	await envValueInput.fill(envValue);

	await Promise.all([
		page.waitForResponse((response) => {
			return (
				response.url().includes('/api/settings/project') && response.request().method() === 'PUT'
			);
		}),
		page.getByRole('button', { name: 'Submit' }).click()
	]);

	await page.reload();

	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');
	await expect(page.getByLabel(`Environment variable key ${envKey}`)).toHaveValue(envKey);
	await expect(page.getByLabel(`Environment variable value ${envValue}`)).toHaveValue(envValue);
});

test('hides a secret environment variable value on the Graph Settings page', async ({ page }) => {
	const graphName = `pw-graph-${crypto.randomUUID()}`;
	const envKey = `PROJECT_SECRET_${crypto.randomUUID().replace(/-/g, '_').toUpperCase()}`;

	await page.goto('/');
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	await page.getByRole('button', { name: 'New graph' }).click();

	const dialog = page.locator('dialog').first();
	await expect(dialog).toBeVisible();

	const inputs = dialog.locator('input[type="text"]');
	await inputs.nth(0).fill(graphName);
	await inputs.nth(1).fill('RonanQuigley');
	await inputs.nth(2).fill('main');
	await inputs.nth(3).fill('ci-cd');

	await dialog.getByRole('button', { name: 'Submit' }).click();
	await expect(page).toHaveURL(/\/graph\/\d+$/);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	await page.click('#viewport', { button: 'right' });
	await page.getByRole('button', { name: 'Graph Settings' }).click();

	await expect(page).toHaveURL(/\/settings\/project\/\d+$/);

	await page.getByRole('button', { name: 'Add' }).click();

	const addedRow = page
		.locator('#environment-vars tbody tr')
		.filter({ has: page.getByPlaceholder('KEY') })
		.last();
	const envKeyInput = addedRow.getByPlaceholder('KEY');
	let envValueInput = addedRow.getByPlaceholder('value');
	let secretCheckbox = addedRow.locator('input[type="checkbox"]');

	await envKeyInput.fill(envKey);
	await envValueInput.fill('BAR');
	await secretCheckbox.check();

	await expect(envValueInput).toHaveAttribute('type', 'password');
	const saveAlertPromise = page.waitForEvent('dialog');

	await page.getByRole('button', { name: 'Submit' }).click();

	const saveAlert = await saveAlertPromise;
	expect(saveAlert.message()).toBe('settings saved!');
	await saveAlert.accept();

	await page.reload();

	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	envValueInput = page.getByLabel('Environment variable value BAR');
	secretCheckbox = page.getByLabel(`Environment variable secret for ${envKey}`);

	await expect(envValueInput).toHaveAttribute('type', 'password');
	await expect(secretCheckbox).toBeChecked();
});

test('does not permit duplicate environment variable keys', async ({ page }) => {
	const graphName = `pw-graph-${crypto.randomUUID()}`;
	const duplicateEnvKey = `DUPLICATE_ENV_${crypto.randomUUID().replace(/-/g, '_').toUpperCase()}`;

	await page.goto('/');
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	await page.getByRole('button', { name: 'New graph' }).click();

	const dialog = page.locator('dialog').first();
	await expect(dialog).toBeVisible();

	const inputs = dialog.locator('input[type="text"]');
	await inputs.nth(0).fill(graphName);
	await inputs.nth(1).fill('RonanQuigley');
	await inputs.nth(2).fill('main');
	await inputs.nth(3).fill('ci-cd');

	await dialog.getByRole('button', { name: 'Submit' }).click();
	await expect(page).toHaveURL(/\/graph\/\d+$/);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	await page.click('#viewport', { button: 'right' });
	await page.getByRole('button', { name: 'Graph Settings' }).click();

	await expect(page).toHaveURL(/\/settings\/project\/\d+$/);

	await page.getByRole('button', { name: 'Add' }).click();
	await page.getByRole('button', { name: 'Add' }).click();
	await page.getByRole('button', { name: 'Add' }).click();

	const envRows = page.locator('#environment-vars tbody tr');
	const firstEnvKeyInput = envRows.nth(0).getByPlaceholder('KEY');
	const secondEnvKeyInput = envRows.nth(1).getByPlaceholder('KEY');
	const thirdEnvKeyInput = envRows.nth(2).getByPlaceholder('KEY');

	await firstEnvKeyInput.fill(duplicateEnvKey);
	await envRows.nth(0).getByPlaceholder('value').fill('BAR');

	await secondEnvKeyInput.fill(duplicateEnvKey);
	await envRows.nth(1).getByPlaceholder('value').fill('BAZ');

	await thirdEnvKeyInput.fill(duplicateEnvKey);
	await envRows.nth(2).getByPlaceholder('value').fill('QUX');

	await expect(firstEnvKeyInput).toHaveClass(/invalid/);
	await expect(secondEnvKeyInput).toHaveClass(/invalid/);
	await expect(thirdEnvKeyInput).toHaveClass(/invalid/);
	await expect(page.getByRole('button', { name: 'Submit' })).toBeDisabled();
});

test('disables submit when organisation, branch and repo are empty', async ({ page }) => {
	// TODO: There should be a test for a bunch of whitespace per input field, that's invalid too
	const graphName = `pw-graph-${crypto.randomUUID()}`;

	await page.goto('/');
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	await page.getByRole('button', { name: 'New graph' }).click();

	const dialog = page.locator('dialog').first();
	await expect(dialog).toBeVisible();

	const inputs = dialog.locator('input[type="text"]');
	await inputs.nth(0).fill(graphName);
	await inputs.nth(1).fill('RonanQuigley');
	await inputs.nth(2).fill('main');
	await inputs.nth(3).fill('ci-cd');

	await dialog.getByRole('button', { name: 'Submit' }).click();
	await expect(page).toHaveURL(/\/graph\/\d+$/);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	await page.click('#viewport', { button: 'right' });
	await page.getByRole('button', { name: 'Graph Settings' }).click();

	await expect(page).toHaveURL(/\/settings\/project\/\d+$/);

	const projectInputs = page.locator('form input[type="text"]');
	await projectInputs.nth(1).fill('');
	await projectInputs.nth(2).fill('');
	await projectInputs.nth(3).fill('');

	await page.waitForTimeout(300);

	await expect(page.getByRole('button', { name: 'Submit' })).toBeDisabled();
});

test('project setting env vars take precedence over global setting env vars', async ({ page }) => {
	const graphName = `pw-graph-${crypto.randomUUID()}`;
	const envKey = `FOO_${crypto.randomUUID().replace(/-/g, '_').toUpperCase()}`;

	await page.goto('/settings/global');
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');
	await expect(page.getByRole('heading', { name: 'Global Settings' })).toBeVisible();

	await page.getByRole('button', { name: 'Add' }).click();
	const addedGlobalRow = page
		.locator('#environment-vars tbody tr')
		.filter({ has: page.getByPlaceholder('KEY') })
		.last();
	await addedGlobalRow.getByPlaceholder('KEY').fill(envKey);
	await addedGlobalRow.getByPlaceholder('value').fill('GLOBAL');

	page.once('dialog', (dialog) => dialog.accept());

	await Promise.all([
		page.waitForResponse((response) => {
			return (
				response.url().includes('/api/settings/global') &&
				response.request().method() === 'PUT' &&
				[200, 201].includes(response.status())
			);
		}),
		page.getByRole('button', { name: 'Submit' }).click()
	]);

	await page.goto('/');
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	await page.getByRole('button', { name: 'New graph' }).click();

	const createDialog = page.locator('dialog').first();
	await expect(createDialog).toBeVisible();

	const inputs = createDialog.locator('input[type="text"]');
	await inputs.nth(0).fill(graphName);
	await inputs.nth(1).fill('RonanQuigley');
	await inputs.nth(2).fill('main');
	await inputs.nth(3).fill('ci-cd');

	await createDialog.getByRole('button', { name: 'Submit' }).click();
	await expect(page).toHaveURL(/\/graph\/\d+$/);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	const graphId = page.url().split('/').pop();

	if (!graphId) {
		throw new Error('Could not resolve graph id for env precedence test');
	}

	await page.click('#viewport', { button: 'right' });
	await page.getByRole('button', { name: 'Graph Settings' }).click();
	await expect(page).toHaveURL(new RegExp(`/settings/project/${graphId}$`));

	await page.getByRole('button', { name: 'Add' }).click();

	const addedProjectRow = page
		.locator('#environment-vars tbody tr')
		.filter({ has: page.getByPlaceholder('KEY') })
		.last();
	await addedProjectRow.getByPlaceholder('KEY').fill(envKey);
	await addedProjectRow.getByPlaceholder('value').fill('PROJECT');

	const projectSaveAlertPromise = page.waitForEvent('dialog');

	await page.getByRole('button', { name: 'Submit' }).click();

	const projectSaveAlert = await projectSaveAlertPromise;
	expect(projectSaveAlert.message()).toBe('settings saved!');
	await projectSaveAlert.accept();

	await page.goto(`/graph/${graphId}`);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	await page.mouse.move(300, 250);
	await Promise.all([
		page.waitForResponse((response) => {
			return response.url().includes('/api/graph') && response.request().method() === 'PUT';
		}),
		page.keyboard.press('n')
	]);
	await expect(page.locator('.node[data-node-id]')).toHaveCount(1);

	const node = page.locator('.node[data-node-id]').first();
	const inlineCommandEditor = node.getByPlaceholder('Command');
	await inlineCommandEditor.click();

	const commandDialog = page.getByRole('dialog');
	await expect(commandDialog).toBeVisible();
	await commandDialog.locator('textarea').fill(`echo \${{ .${envKey} }}`);

	await Promise.all([
		page.waitForResponse((response) => {
			return response.url().includes('/api/graph') && response.request().method() === 'PUT';
		}),
		commandDialog.getByRole('button', { name: 'Submit' }).click()
	]);
	await expect(inlineCommandEditor).toHaveValue(`echo \${{ .${envKey} }}`);

	const triggerResponsePromise = page.waitForResponse((response) => {
		return (
			response.url().includes('/api/builds/trigger') &&
			response.request().method() === 'POST' &&
			response.status() === 202
		);
	});

	await page.click('#viewport', { button: 'right' });
	await page.getByRole('button', { name: 'Trigger Build' }).click();
	await triggerResponsePromise;

	await node.getByRole('link', { name: 'Build History' }).click();
	await expect(page).toHaveURL(/\/graph\/\d+\/node\/[^/]+\/builds$/);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	const buildRow = page.locator('.build-table tbody tr').first();
	await expect(buildRow).toBeVisible({ timeout: 10000 });
	await buildRow.locator('a').first().click();

	await expect(page).toHaveURL(/\/builds\/[^/]+$/);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');
	await expect(page.getByTestId('log-viewer')).toContainText('PROJECT', { timeout: 5000 });
});
