import { expect, test } from '@playwright/test';

test('navigates from the homepage to global settings', async ({ page }) => {
	await page.goto('/');
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	const globalSettingsLink = page.getByRole('link', {
		name: 'Global Settings'
	});

	await expect(globalSettingsLink).toBeVisible();
	await expect(globalSettingsLink).toHaveAttribute('href', '/settings/global');

	await globalSettingsLink.click();

	await expect(page).toHaveURL(/\/settings\/global$/);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');
	await expect(page.getByRole('heading', { name: 'Global Settings' })).toBeVisible();
});

test('saves edited global environment variables and keeps them after a hard refresh', async ({
	page
}) => {
	const envKey = `GLOBAL_ENV_${crypto.randomUUID().replace(/-/g, '_').toUpperCase()}`;
	const envValue = `value-${crypto.randomUUID()}`;

	await page.goto('/settings/global');
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');
	await expect(page.getByRole('heading', { name: 'Global Settings' })).toBeVisible();

	await page.getByRole('button', { name: 'Add' }).click();
	const addedRow = page
		.locator('#environment-vars tbody tr')
		.filter({ has: page.getByPlaceholder('KEY') })
		.last();
	const envKeyInput = addedRow.getByPlaceholder('KEY');
	const envValueInput = addedRow.getByPlaceholder('value');

	await envKeyInput.fill(envKey);
	await envValueInput.fill(envValue);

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

	await page.reload();

	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');
	await expect(page.getByLabel(`Environment variable key ${envKey}`)).toHaveValue(envKey);
	await expect(page.getByLabel(`Environment variable value ${envValue}`)).toHaveValue(envValue);
});

test('obfuscates a secret environment variable value on the global settings page', async ({
	page
}) => {
	const envKey = `GLOBAL_SECRET_${crypto.randomUUID().replace(/-/g, '_').toUpperCase()}`;

	await page.goto('/settings/global');
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');
	await expect(page.getByRole('heading', { name: 'Global Settings' })).toBeVisible();

	await page.getByRole('button', { name: 'Add' }).click();
	const addedRow = page
		.locator('#environment-vars tbody tr')
		.filter({ has: page.getByPlaceholder('KEY') })
		.last();
	const envKeyInput = addedRow.getByPlaceholder('KEY');
	const envValueInput = addedRow.getByPlaceholder('value');
	const secretCheckbox = addedRow.locator('input[type="checkbox"]');

	await envKeyInput.fill(envKey);
	await envValueInput.fill('super-secret-value');
	await secretCheckbox.check();

	await expect(envValueInput).toHaveAttribute('type', 'password');
	await expect(envValueInput).not.toHaveAttribute('type', 'text');
});

test('saves global settings with use local repo enabled and no github token', async ({ page }) => {
	// TODO: This test is kinda flawed, the checkbox can already be checked before the test starts, should we spin up a separate blank db for this one?
	await page.goto('/settings/global');
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');
	await expect(page.getByRole('heading', { name: 'Global Settings' })).toBeVisible();

	const useLocalRepoCheckbox = page.getByLabel('Use Local Repos');
	await useLocalRepoCheckbox.check();
	await expect(useLocalRepoCheckbox).toBeChecked();

	const githubTokenInput = page.getByLabel('Github Access Token');
	await githubTokenInput.fill('');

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
});

test('triggering a build succeeds when use local repo is enabled in global settings', async ({
	page
}) => {
	await page.goto('/settings/global');
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');
	await expect(page.getByRole('heading', { name: 'Global Settings' })).toBeVisible();

	const useLocalRepoCheckbox = page.getByLabel('Use Local Repos');

	await useLocalRepoCheckbox.setChecked(true);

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

	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(1);

	const node = page.locator('.node[data-node-id]').first();
	const inlineCommandEditor = node.getByPlaceholder('Command');
	await inlineCommandEditor.click();

	const commandDialog = page.getByRole('dialog');
	await expect(commandDialog).toBeVisible();
	await commandDialog.locator('textarea').fill('sleep 3');
	await commandDialog.getByRole('button', { name: 'Submit' }).click();
	await expect(inlineCommandEditor).toHaveValue('sleep 3');

	const triggerResponsePromise = page.waitForResponse((response) => {
		return (
			response.url().includes('/api/builds/trigger') &&
			response.request().method() === 'POST' &&
			response.status() === 202
		);
	});

	await page.click('#viewport', { button: 'right' });
	await page.getByRole('button', { name: 'Trigger Build' }).click();

	const triggerResponse = await triggerResponsePromise;
	expect(triggerResponse.status()).toBe(202);
});
