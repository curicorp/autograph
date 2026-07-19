import { expect, test } from '@playwright/test';

test('deletes two selected graphs from the homepage', async ({ page }) => {
	const firstGraphName = `pw-home-${crypto.randomUUID()}`;
	const secondGraphName = `pw-home-${crypto.randomUUID()}`;
	let firstGraphId = '';
	let secondGraphId = '';

	await page.goto('/');
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	await page.getByRole('button', { name: 'New graph' }).click();
	let dialog = page.locator('dialog').first();
	await expect(dialog).toBeVisible();

	let inputs = dialog.locator('input[type="text"]');
	await inputs.nth(0).fill(firstGraphName);
	await inputs.nth(1).fill('RonanQuigley');
	await inputs.nth(2).fill('main');
	await inputs.nth(3).fill('ci-cd');
	await dialog.getByRole('button', { name: 'Submit' }).click();
	await expect(page).toHaveURL(/\/graph\/\d+$/);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');
	firstGraphId = page.url().split('/').pop() ?? '';

	await page.goto('/');
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	await page.getByRole('button', { name: 'New graph' }).click();
	dialog = page.locator('dialog').first();
	await expect(dialog).toBeVisible();

	inputs = dialog.locator('input[type="text"]');
	await inputs.nth(0).fill(secondGraphName);
	await inputs.nth(1).fill('RonanQuigley');
	await inputs.nth(2).fill('main');
	await inputs.nth(3).fill('ci-cd');
	await dialog.getByRole('button', { name: 'Submit' }).click();
	await expect(page).toHaveURL(/\/graph\/\d+$/);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');
	secondGraphId = page.url().split('/').pop() ?? '';

	if (!firstGraphId || !secondGraphId) {
		throw new Error('Could not resolve graph ids for homepage delete test');
	}

	await page.goto('/');
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	await expect(page.getByText(firstGraphId, { exact: true })).toBeVisible();
	await expect(page.getByText(secondGraphId, { exact: true })).toBeVisible();

	await page.getByLabel(`Select graph ${firstGraphId}`).check();
	await page.getByLabel(`Select graph ${secondGraphId}`).check();

	await page.getByRole('button', { name: 'Delete Selected' }).click();

	const confirmationDialog = page.locator('dialog', { hasText: 'Delete' }).last();
	await expect(confirmationDialog).toBeVisible();
	await confirmationDialog.getByRole('button', { name: 'Delete' }).click();

	await expect(page.getByText(firstGraphId, { exact: true })).toHaveCount(0);
	await expect(page.getByText(secondGraphId, { exact: true })).toHaveCount(0);
});
