import { expect, test } from '@playwright/test';

test('creates a graph and lands on the graph page', async ({ page }) => {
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
});

test('updates the url with a zoom level less than 1 when zooming out', async ({ page }) => {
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
	await expect(page.locator('#viewport')).toBeVisible();

	await expect
		.poll(
			async () => {
				await page.locator('#viewport').hover();
				await page.mouse.wheel(0, 400);
				await page.waitForTimeout(150);
				const zoom = new URL(page.url()).searchParams.get('zoom');
				return zoom ? Number(zoom) : null;
			},
			{ timeout: 10000 }
		)
		.toBeLessThan(1);
});

test('updates the url with a zoom level greater than 1 when zooming in', async ({ page }) => {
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
	await expect(page.locator('#viewport')).toBeVisible();

	await expect
		.poll(
			async () => {
				await page.locator('#viewport').hover();
				await page.mouse.wheel(0, -400);
				await page.waitForTimeout(150);
				const zoom = new URL(page.url()).searchParams.get('zoom');
				return zoom ? Number(zoom) : null;
			},
			{ timeout: 10000 }
		)
		.toBeGreaterThan(1);
});

test('shows pan back to content when panning a node off screen', async ({ page }) => {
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

	const viewport = page.locator('#viewport');
	await expect(viewport).toBeVisible();

	await page.mouse.move(300, 250);

	await page.keyboard.press('n');

	await expect(page.locator('.node[data-node-id]')).toHaveCount(1);

	const node = page.locator('.node[data-node-id]').first();
	await expect(node).toBeVisible();

	const viewportBox = await viewport.boundingBox();

	if (!viewportBox) {
		throw new Error('Could not resolve viewport bounds for pan test');
	}

	const startX = viewportBox.x + viewportBox.width / 2;
	const startY = viewportBox.y + viewportBox.height / 2;

	await page.mouse.move(startX, startY);
	await page.mouse.down();
	// Pan distance must be large enough to push the node past the right edge of the viewport
	// even when the viewport is wider than the default 1280px Playwright size.
	const panDistance = Math.max(2000, viewportBox.width * 2);
	await page.mouse.move(startX + panDistance, startY, { steps: 20 });
	await page.mouse.up();

	await expect(node).not.toBeInViewport();
	await expect(page.getByRole('button', { name: 'Back to Content' })).toBeVisible({
		timeout: 3000
	});
});

test('does not show pan back to content when a fresh graph has one visible node', async ({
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

	const viewport = page.locator('#viewport');
	await expect(viewport).toBeVisible();

	await page.mouse.move(300, 250);
	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(1);

	await expect(page.locator('.node[data-node-id]').first()).toBeInViewport();

	const panBackButton = page.getByRole('button', { name: 'Back to Content' });
	await expect
		.poll(
			async () => {
				return await panBackButton.isVisible().catch(() => false);
			},
			{ timeout: 800, intervals: [50] }
		)
		.toBe(false);
});

test('creates a graph and connects two nodes together', async ({ page }) => {
	const graphName = `pw-graph-${crypto.randomUUID()}`;

	await page.goto('/');
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	const newGraphButton = page.getByRole('button', { name: 'New graph' });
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

	const viewport = page.locator('#viewport');
	await expect(viewport).toBeVisible();

	await page.mouse.move(300, 250);
	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(1);

	await page.mouse.move(900, 250);
	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(2);

	const firstNode = page.locator('.node[data-node-id]').nth(0);
	const secondNode = page.locator('.node[data-node-id]').nth(1);

	const outputConnector = firstNode.locator(
		'[data-interaction-type="connector"][data-connector-type="output"]'
	);
	const inputConnector = secondNode.locator(
		'[data-interaction-type="connector"][data-connector-type="input"]'
	);

	const outputBox = await outputConnector.boundingBox();
	const inputBox = await inputConnector.boundingBox();

	if (!outputBox || !inputBox) {
		throw new Error('Could not resolve connector positions for drag test');
	}

	await expect(page.locator('#svg-portal path.cord-line')).toHaveCount(0);

	await page.mouse.move(outputBox.x + outputBox.width / 2, outputBox.y + outputBox.height / 2);
	await page.mouse.down();
	await page.mouse.move(inputBox.x + inputBox.width / 2, inputBox.y + inputBox.height / 2, {
		steps: 12
	});
	await page.mouse.up();

	await expect(page.locator('#svg-portal path.cord-line')).toHaveCount(1);
});

test('removes a cord connection by clicking the remove connection button', async ({ page }) => {
	const graphName = `pw-graph-${crypto.randomUUID()}`;

	await page.goto('/');
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	const newGraphButton = page.getByRole('button', { name: 'New graph' });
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

	const viewport = page.locator('#viewport');
	await expect(viewport).toBeVisible();

	await page.mouse.move(300, 250);
	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(1);

	await page.mouse.move(900, 250);
	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(2);

	const firstNode = page.locator('.node[data-node-id]').nth(0);
	const secondNode = page.locator('.node[data-node-id]').nth(1);

	const firstNodeId = await firstNode.getAttribute('data-node-id');
	const secondNodeId = await secondNode.getAttribute('data-node-id');

	if (!firstNodeId || !secondNodeId) {
		throw new Error('Could not resolve both node ids for remove-connection test');
	}

	const outputConnector = firstNode.locator(
		'[data-interaction-type="connector"][data-connector-type="output"]'
	);
	const inputConnector = secondNode.locator(
		'[data-interaction-type="connector"][data-connector-type="input"]'
	);

	const outputBox = await outputConnector.boundingBox();
	const inputBox = await inputConnector.boundingBox();

	if (!outputBox || !inputBox) {
		throw new Error('Could not resolve connector positions for remove-connection test');
	}

	await expect(page.locator('#svg-portal path.cord-line')).toHaveCount(0);

	await page.mouse.move(outputBox.x + outputBox.width / 2, outputBox.y + outputBox.height / 2);
	await page.mouse.down();
	await page.mouse.move(inputBox.x + inputBox.width / 2, inputBox.y + inputBox.height / 2, {
		steps: 12
	});
	await page.mouse.up();

	await expect(page.locator('#svg-portal path.cord-line')).toHaveCount(1);

	const removeConnectionButton = page.getByRole('button', {
		name: `Remove connection between ${secondNodeId} and ${firstNodeId}`
	});

	await expect(removeConnectionButton).toBeVisible();
	await Promise.all([
		page.waitForResponse((response) => {
			return response.url().includes('/api/graph') && response.request().method() === 'PUT';
		}),
		removeConnectionButton.click()
	]);

	await expect(page.locator('#svg-portal path.cord-line')).toHaveCount(0);
	await expect(removeConnectionButton).toHaveCount(0);

	await page.reload();
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');
	await expect(page.locator('#svg-portal path.cord-line')).toHaveCount(0);
	await expect(
		page.getByRole('button', {
			name: `Remove connection between ${secondNodeId} and ${firstNodeId}`
		})
	).toHaveCount(0);
});

test('updates the node command text from the command dialog', async ({ page }) => {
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

	await page.mouse.move(300, 250);
	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(1);

	const node = page.locator('.node[data-node-id]').first();
	const nodeId = await node.getAttribute('data-node-id');

	if (!nodeId) {
		throw new Error('Could not resolve node id for command dialog test');
	}

	const inlineCommandEditor = node.getByPlaceholder('Command');
	await inlineCommandEditor.click();

	const commandDialog = page.getByRole('dialog');
	await expect(commandDialog).toBeVisible();
	await expect(page).toHaveURL(new RegExp(`nodeCommandDialogId=${nodeId}$`));

	const dialogTextarea = commandDialog.locator('textarea');
	await dialogTextarea.fill('echo playwright-test');
	await commandDialog.getByRole('button', { name: 'Submit' }).click();

	await expect(commandDialog).not.toBeVisible();
	await expect(page).not.toHaveURL(/nodeCommandDialogId=/);
	await expect(inlineCommandEditor).toHaveValue('echo playwright-test');
});

test('deletes a node from the graph page', async ({ page }) => {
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

	await page.mouse.move(300, 250);
	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(1);

	const node = page.locator('.node[data-node-id]').first();
	const nodeId = await node.getAttribute('data-node-id');

	if (!nodeId) {
		throw new Error('Could not resolve node id for delete persistence test');
	}

	await node.getByRole('button', { name: 'Delete Node' }).click();

	await expect(page.locator(`.node[data-node-id="${nodeId}"]`)).toHaveCount(0);

	await page.reload();
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');
	await expect(page.locator(`.node[data-node-id="${nodeId}"]`)).toHaveCount(0);
});

test('does not reopen an orphaned build dialog history entry after deleting its node', async ({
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

	await page.mouse.move(200, 250);
	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(1);

	const node = page.locator('.node[data-node-id]').first();
	const nodeId = await node.getAttribute('data-node-id');

	if (!nodeId) {
		throw new Error('Could not resolve node id for orphaned build dialog history test');
	}

	await node.getByRole('button', { name: 'Open build dialog' }).click();

	const buildDialog = page.getByRole('dialog');
	await expect(buildDialog).toBeVisible();
	expect(new URL(page.url()).searchParams.get('nodeBuildDialogId')).toBe(nodeId);

	await node.getByRole('button', { name: /Delete (Me|Node)/ }).click();

	await expect(page.locator(`.node[data-node-id="${nodeId}"]`)).toHaveCount(0);
	await expect(buildDialog).not.toBeVisible();
	await expect(page).not.toHaveURL(/nodeBuildDialogId=/);

	await page.goBack();

	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');
	await expect(page.getByRole('dialog')).not.toBeVisible();
	await expect(page.locator(`.node[data-node-id="${nodeId}"]`)).toHaveCount(0);

	const viewport = page.locator('#viewport');
	await expect(viewport).toBeVisible();
});

test('keeps the same node after a hard refresh', async ({ page }) => {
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

	await page.mouse.move(300, 250);
	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(1);

	const node = page.locator('.node[data-node-id]').first();
	const nodeId = await node.getAttribute('data-node-id');

	if (!nodeId) {
		throw new Error('Could not resolve node id for refresh persistence test');
	}

	await page.reload();
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');
	await expect(page.locator(`.node[data-node-id="${nodeId}"]`)).toHaveCount(1);
});

test('shows a successful node build in build history', async ({ page }) => {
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

	await page.mouse.move(300, 250);
	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(1);

	const node = page.locator('.node[data-node-id]').first();
	await node.getByRole('button', { name: 'Open build dialog' }).click();

	// Scope explicitly to the build (git) dialog by its accessible name so we never
	// accidentally interact with the synchronise-failure WarningDialog, which also
	// exposes an "Esc to close" button. See git-dialog.svelte (aria-labelledby="git-dialog-title").
	const buildDialog = page.getByRole('dialog', { name: /Build Node/ });
	await expect(buildDialog).toBeVisible();
	await buildDialog.getByRole('button', { name: 'Run Build' }).click();

	await node.getByRole('link', { name: 'Build History' }).click();
	await expect(page).toHaveURL(/\/graph\/\d+\/node\/[^/]+\/builds$/);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');
	await expect(page.getByText('Node Completed Successfully', { exact: true })).toBeVisible({
		timeout: 5000
	});
});

test('shows a failed node build in build history after editing the command', async ({ page }) => {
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

	await page.mouse.move(300, 250);
	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(1);

	const node = page.locator('.node[data-node-id]').first();
	const inlineCommandEditor = node.getByPlaceholder('Command');
	await inlineCommandEditor.click();

	const commandDialog = page.getByRole('dialog');
	await expect(commandDialog).toBeVisible();
	await commandDialog.locator('textarea').fill('exit 1');
	await commandDialog.getByRole('button', { name: 'Submit' }).click();
	await expect(inlineCommandEditor).toHaveValue('exit 1');

	await node.getByRole('button', { name: 'Open build dialog' }).click();

	// Scope explicitly to the build (git) dialog by its accessible name so we never
	// accidentally interact with the synchronise-failure WarningDialog, which also
	// exposes an "Esc to close" button. See git-dialog.svelte (aria-labelledby="git-dialog-title").
	const buildDialog = page.getByRole('dialog', { name: /Build Node/ });
	await expect(buildDialog).toBeVisible();
	await buildDialog.getByRole('button', { name: 'Run Build' }).click();

	await node.getByRole('link', { name: 'Build History' }).click();
	await expect(page).toHaveURL(/\/graph\/\d+\/node\/[^/]+\/builds$/);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');
	await expect(page.getByText('Node Completed Failed', { exact: true })).toBeVisible({
		timeout: 5000
	});
});

test('does not execute the downstream node when the first node in a chain fails', async ({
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

	const graphUrl = new URL(page.url());
	const graphId = graphUrl.pathname.split('/').at(-1);
	if (!graphId) {
		throw new Error('Could not resolve graph id for chained failure test');
	}

	await page.mouse.move(300, 250);
	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(1);

	await page.mouse.move(900, 250);
	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(2);

	const firstNode = page.locator('.node[data-node-id]').nth(0);
	const secondNode = page.locator('.node[data-node-id]').nth(1);

	const firstNodeId = await firstNode.getAttribute('data-node-id');
	const secondNodeId = await secondNode.getAttribute('data-node-id');

	if (!firstNodeId || !secondNodeId) {
		throw new Error('Could not resolve both node ids for chained failure test');
	}

	const outputConnector = firstNode.locator(
		'[data-interaction-type="connector"][data-connector-type="output"]'
	);
	const inputConnector = secondNode.locator(
		'[data-interaction-type="connector"][data-connector-type="input"]'
	);

	const outputBox = await outputConnector.boundingBox();
	const inputBox = await inputConnector.boundingBox();

	if (!outputBox || !inputBox) {
		throw new Error('Could not resolve connector positions for chained failure test');
	}

	await page.mouse.move(outputBox.x + outputBox.width / 2, outputBox.y + outputBox.height / 2);
	await page.mouse.down();
	await page.mouse.move(inputBox.x + inputBox.width / 2, inputBox.y + inputBox.height / 2, {
		steps: 12
	});
	await page.mouse.up();

	await expect(page.locator('#svg-portal path.cord-line')).toHaveCount(1);

	const firstNodeInlineCommandEditor = firstNode.getByPlaceholder('Command');
	await firstNodeInlineCommandEditor.click();

	const commandDialog = page.getByRole('dialog');
	await expect(commandDialog).toBeVisible();
	await commandDialog.locator('textarea').fill('exit 1');
	await commandDialog.getByRole('button', { name: 'Submit' }).click();
	await expect(firstNodeInlineCommandEditor).toHaveValue('exit 1');

	const secondNodeInlineCommandEditor = secondNode.getByPlaceholder('Command');
	await secondNodeInlineCommandEditor.click();

	await expect(commandDialog).toBeVisible();
	await commandDialog.locator('textarea').fill('echo should-not-run');
	await commandDialog.getByRole('button', { name: 'Submit' }).click();
	await expect(secondNodeInlineCommandEditor).toHaveValue('echo should-not-run');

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

	await page.goto(`/graph/${graphId}/node/${firstNodeId}/builds`);
	await expect(page).toHaveURL(new RegExp(`/graph/${graphId}/node/${firstNodeId}/builds$`));
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');
	await expect(page.getByText('Node Completed Failed', { exact: true })).toBeVisible({
		timeout: 10000
	});
	await expect(page.locator('.build-table tbody tr')).toHaveCount(1);

	await page.goto(`/graph/${graphId}/node/${secondNodeId}/builds`);
	await expect(page).toHaveURL(new RegExp(`/graph/${graphId}/node/${secondNodeId}/builds$`));
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');
	await expect(page.locator('.build-table tbody tr')).toHaveCount(1);
	await expect(page.getByText('Node Dependency Failed', { exact: true })).toBeVisible();
});

test('shows a running node build in build history for a long-running command', async ({ page }) => {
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

	await page.mouse.move(300, 250);
	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(1);

	const node = page.locator('.node[data-node-id]').first();
	const inlineCommandEditor = node.getByPlaceholder('Command');
	await inlineCommandEditor.click();

	const commandDialog = page.getByRole('dialog');
	await expect(commandDialog).toBeVisible();
	await commandDialog.locator('textarea').fill('echo test && sleep 10');
	await commandDialog.getByRole('button', { name: 'Submit' }).click();
	await expect(inlineCommandEditor).toHaveValue('echo test && sleep 10');

	// await page.waitForTimeout(2000);

	await node.getByRole('button', { name: 'Open build dialog' }).click();

	// Scope explicitly to the build (git) dialog by its accessible name so we never
	// accidentally interact with the synchronise-failure WarningDialog, which also
	// exposes an "Esc to close" button. See git-dialog.svelte (aria-labelledby="git-dialog-title").
	const buildDialog = page.getByRole('dialog', { name: /Build Node/ });
	await expect(buildDialog).toBeVisible();
	await buildDialog.getByRole('button', { name: 'Run Build' }).click();

	await node.getByRole('link', { name: 'Build History' }).click();
	await expect(page).toHaveURL(/\/graph\/\d+\/node\/[^/]+\/builds$/);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');
	await expect(page.getByText('Node Running', { exact: true })).toBeVisible({
		timeout: 5000
	});
});

test('keeps two nodes after refresh and keeps them deleted after another refresh using both creation and deletion paths', async ({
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

	const viewport = page.locator('#viewport');
	await expect(viewport).toBeVisible();

	await page.mouse.move(300, 250);
	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(1);

	await page.click('#viewport', { button: 'right' });
	await page.getByRole('button', { name: 'Create Node' }).click();
	await expect(page.locator('.node[data-node-id]')).toHaveCount(2);

	const firstNode = page.locator('.node[data-node-id]').nth(0);
	const secondNode = page.locator('.node[data-node-id]').nth(1);
	const firstNodeId = await firstNode.getAttribute('data-node-id');
	const secondNodeId = await secondNode.getAttribute('data-node-id');

	if (!firstNodeId || !secondNodeId) {
		throw new Error('Could not resolve both node ids for create/delete coverage test');
	}

	await page.reload();
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');
	await expect(page.locator(`.node[data-node-id="${firstNodeId}"]`)).toHaveCount(1);
	await expect(page.locator(`.node[data-node-id="${secondNodeId}"]`)).toHaveCount(1);

	const firstNodeAfterRefresh = page.locator(`.node[data-node-id="${firstNodeId}"]`);
	const secondNodeAfterRefresh = page.locator(`.node[data-node-id="${secondNodeId}"]`);

	await firstNodeAfterRefresh.hover();
	await page.keyboard.press('d');
	await expect(page.locator(`.node[data-node-id="${firstNodeId}"]`)).toHaveCount(0);

	await secondNodeAfterRefresh.getByRole('button', { name: 'Delete Node' }).click();
	await expect(page.locator(`.node[data-node-id="${secondNodeId}"]`)).toHaveCount(0);

	await page.reload();
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');
	await expect(page.locator(`.node[data-node-id="${firstNodeId}"]`)).toHaveCount(0);
	await expect(page.locator(`.node[data-node-id="${secondNodeId}"]`)).toHaveCount(0);
});

test('streams build logs on the build details page for a running build', async ({ page }) => {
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

	await page.mouse.move(300, 250);
	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(1);

	const node = page.locator('.node[data-node-id]').first();
	const inlineCommandEditor = node.getByPlaceholder('Command');
	await inlineCommandEditor.click();

	const commandDialog = page.getByRole('dialog');
	await expect(commandDialog).toBeVisible();
	await commandDialog.locator('textarea').fill('for i in {1..60}; do echo "$i"; sleep 1; done');
	await commandDialog.getByRole('button', { name: 'Submit' }).click();
	await expect(inlineCommandEditor).toHaveValue('for i in {1..60}; do echo "$i"; sleep 1; done');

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
	const triggerResponseBody = (await triggerResponse.json()) as {
		Status: string;
		Message: string;
		CommitSha: string;
	};
	if (!triggerResponseBody.Message) {
		throw new Error('Build trigger response did not include a run id in Message');
	}

	await node.getByRole('link', { name: 'Build History' }).click();
	await expect(page).toHaveURL(/\/graph\/\d+\/node\/[^/]+\/builds$/);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	const buildRow = page.locator('.build-table tbody tr').first();
	await expect(buildRow).toBeVisible({ timeout: 10000 });

	await buildRow.locator('a').first().click();

	await expect(page).toHaveURL(/\/builds\/[^/]+$/);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	const logViewer = page.getByTestId('log-viewer');
	const logEntries = logViewer.locator('.log-line');
	await expect(logEntries.first()).toBeVisible({ timeout: 5000 });

	const initialLogCount = await logEntries.count();
	await expect
		.poll(
			async () => {
				return await logEntries.count();
			},
			{ timeout: 8000 }
		)
		.toBeGreaterThanOrEqual(initialLogCount + 3);
});

test('templates in an environment variable when one is supplied with the {{ }} delims', async ({
	page
}) => {
	const graphName = `pw-graph-${crypto.randomUUID()}`;
	const envKey = `GRAPH_ENV_${crypto.randomUUID().replace(/-/g, '_').toUpperCase()}`;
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

	await page.goBack();
	await page.goBack();
	await expect(page).toHaveURL(/\/$/);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');
	await page.getByRole('link', { name: graphName }).click();
	await expect(page).toHaveURL(/\/graph\/\d+$/);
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
	await expect(page.getByTestId('log-viewer')).toContainText(envValue, { timeout: 10000 });
});

test('disables trigger build, cancel build and disconnect nodes when there are no nodes', async ({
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
	await expect(page.locator('#viewport')).toBeVisible();

	await page.click('#viewport', { button: 'right' });

	await expect(page.getByRole('button', { name: 'Trigger Build' })).toBeDisabled();
	await expect(page.getByRole('button', { name: 'Cancel Build' })).toBeDisabled();
	await expect(page.getByRole('button', { name: 'Disconnect Nodes' })).toBeDisabled();
});

test('shows an alert when the backend fails during a build trigger', async ({ page }) => {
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

	await page.route('**/api/builds/trigger', (route) =>
		route.fulfill({ status: 500, body: 'simulated backend failure' })
	);

	// TODO I don't see the dialog here???
	const dialogPromise = page.waitForEvent('dialog');

	await page.click('#viewport', { button: 'right' });
	await page.getByRole('button', { name: 'Trigger Build' }).click();

	const alertDialog = await dialogPromise;
	expect(alertDialog.message()).toBe('simulated backend failure');
	await alertDialog.accept();
});

test('disables disconnect nodes but enables trigger build and delete nodes with one node', async ({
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

	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(1);

	await page.click('#viewport', { button: 'right' });

	await expect(page.getByRole('button', { name: 'Disconnect Nodes' })).toBeDisabled();
	await expect(page.getByRole('button', { name: 'Trigger Build' })).toBeEnabled();
	await expect(page.getByRole('button', { name: 'Delete Nodes' })).toBeEnabled();
});

test('can cancel a running build from the context menu', async ({ page }) => {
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
	await commandDialog.locator('textarea').fill('sleep 10');
	await commandDialog.getByRole('button', { name: 'Submit' }).click();
	await expect(inlineCommandEditor).toHaveValue('sleep 10');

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

	await page.waitForTimeout(1500);

	await page.click('#viewport', { button: 'right' });

	await expect(page.getByRole('button', { name: 'Cancel Build' })).toBeEnabled();

	const cancelResponsePromise = page.waitForResponse((response) => {
		return response.url().includes('/api/builds/cancel') && response.request().method() === 'POST';
	});

	await page.getByRole('button', { name: 'Cancel Build' }).click();
	await cancelResponsePromise;

	await expect(page.locator('.node .status').filter({ hasText: 'Cancelled' })).toBeVisible({
		timeout: 5000
	});
});

test('shows Running copy on the node when a build starts', async ({ page }) => {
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
	await triggerResponsePromise;

	await expect(page.locator('.node .status').filter({ hasText: 'Running' })).toBeVisible({
		timeout: 5000
	});
});

test('shows Success copy on the node which then disappears', async ({ page }) => {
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

	await expect(node.locator('.status').filter({ hasText: 'Success' })).toBeVisible({
		timeout: 6000
	});

	await expect(node.locator('.outer')).toHaveCSS('opacity', '0', {
		timeout: 10000
	});
});

test('shows Error copy on the node with a broken command', async ({ page }) => {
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
	await commandDialog.locator('textarea').fill('exit 1');
	await commandDialog.getByRole('button', { name: 'Submit' }).click();
	await expect(inlineCommandEditor).toHaveValue('exit 1');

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

	await expect(node.locator('.status').filter({ hasText: 'Error' })).toBeVisible({
		timeout: 6000
	});
});

test('clears Error and shows Success after fixing a broken command', async ({ page }) => {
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
	let inlineCommandEditor = node.getByPlaceholder('Command');
	await inlineCommandEditor.click();

	const commandDialog = page.getByRole('dialog');
	await expect(commandDialog).toBeVisible();
	await commandDialog.locator('textarea').fill('exit 1');
	await commandDialog.getByRole('button', { name: 'Submit' }).click();
	await expect(inlineCommandEditor).toHaveValue('exit 1');

	let triggerResponsePromise = page.waitForResponse((response) => {
		return (
			response.url().includes('/api/builds/trigger') &&
			response.request().method() === 'POST' &&
			response.status() === 202
		);
	});

	await page.click('#viewport', { button: 'right' });
	await page.getByRole('button', { name: 'Trigger Build' }).click();
	await triggerResponsePromise;

	await expect(node.locator('.status').filter({ hasText: 'Error' })).toBeVisible({
		timeout: 8000
	});

	inlineCommandEditor = node.getByPlaceholder('Command');
	await inlineCommandEditor.click();

	await expect(commandDialog).toBeVisible();
	await commandDialog.locator('textarea').fill('');
	await commandDialog.getByRole('button', { name: 'Submit' }).click();
	await expect(inlineCommandEditor).toHaveValue('');

	triggerResponsePromise = page.waitForResponse((response) => {
		return (
			response.url().includes('/api/builds/trigger') &&
			response.request().method() === 'POST' &&
			response.status() === 202
		);
	});

	await page.click('#viewport', { button: 'right' });
	await page.getByRole('button', { name: 'Trigger Build' }).click();
	await triggerResponsePromise;

	await expect(node.locator('.status').filter({ hasText: 'Error' })).not.toBeVisible({
		timeout: 3000
	});
	await expect(node.locator('.status').filter({ hasText: 'Success' })).toBeVisible({
		timeout: 5000
	});
});

test('shows Error on the parent and Failed Upstream on the child, with both persisting after disconnect', async ({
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

	await page.mouse.move(300, 250);
	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(1);

	await page.mouse.move(900, 250);
	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(2);

	const firstNode = page.locator('.node[data-node-id]').nth(0);
	const secondNode = page.locator('.node[data-node-id]').nth(1);

	const outputConnector = firstNode.locator(
		'[data-interaction-type="connector"][data-connector-type="output"]'
	);
	const inputConnector = secondNode.locator(
		'[data-interaction-type="connector"][data-connector-type="input"]'
	);

	const outputBox = await outputConnector.boundingBox();
	const inputBox = await inputConnector.boundingBox();

	if (!outputBox || !inputBox) {
		throw new Error('Could not resolve connector positions for persist test');
	}

	await page.mouse.move(outputBox.x + outputBox.width / 2, outputBox.y + outputBox.height / 2);
	await page.mouse.down();
	await page.mouse.move(inputBox.x + inputBox.width / 2, inputBox.y + inputBox.height / 2, {
		steps: 12
	});
	await page.mouse.up();

	await expect(page.locator('#svg-portal path.cord-line')).toHaveCount(1);

	const firstNodeInlineCommandEditor = firstNode.getByPlaceholder('Command');
	await firstNodeInlineCommandEditor.click();

	const commandDialog = page.getByRole('dialog');
	await expect(commandDialog).toBeVisible();
	await commandDialog.locator('textarea').fill('exit 1');
	await commandDialog.getByRole('button', { name: 'Submit' }).click();
	await expect(firstNodeInlineCommandEditor).toHaveValue('exit 1');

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

	await expect(firstNode.locator('.status').filter({ hasText: 'Error' })).toBeVisible({
		timeout: 8000
	});
	await expect(secondNode.locator('.status').filter({ hasText: 'Failed Upstream' })).toBeVisible({
		timeout: 8000
	});

	const cordDeleteButton = page.getByRole('button', {
		name: /Remove connection between/
	});
	await cordDeleteButton.click();

	await expect(page.locator('#svg-portal path.cord-line')).toHaveCount(0);

	await expect(firstNode.locator('.status').filter({ hasText: 'Error' })).toBeVisible();
	await expect(secondNode.locator('.status').filter({ hasText: 'Failed Upstream' })).toBeVisible();
});

test('shows Error, Failed Upstream and Success for three nodes with partial connections', async ({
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

	await page.mouse.move(300, 250);
	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(1);

	await page.mouse.move(900, 250);
	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(2);

	const firstNode = page.locator('.node[data-node-id]').nth(0);
	const secondNode = page.locator('.node[data-node-id]').nth(1);

	const outputConnector = firstNode.locator(
		'[data-interaction-type="connector"][data-connector-type="output"]'
	);
	const inputConnector = secondNode.locator(
		'[data-interaction-type="connector"][data-connector-type="input"]'
	);

	const outputBox = await outputConnector.boundingBox();
	const inputBox = await inputConnector.boundingBox();

	if (!outputBox || !inputBox) {
		throw new Error('Could not resolve connector positions for three-node test');
	}

	await page.mouse.move(outputBox.x + outputBox.width / 2, outputBox.y + outputBox.height / 2);
	await page.mouse.down();
	await page.mouse.move(inputBox.x + inputBox.width / 2, inputBox.y + inputBox.height / 2, {
		steps: 12
	});
	await page.mouse.up();

	await expect(page.locator('#svg-portal path.cord-line')).toHaveCount(1);

	await page.mouse.move(1000, 600);
	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(3);

	const thirdNode = page.locator('.node[data-node-id]').nth(2);

	const firstNodeInlineCommandEditor = firstNode.getByPlaceholder('Command');
	await firstNodeInlineCommandEditor.click();

	const commandDialog = page.getByRole('dialog');
	await expect(commandDialog).toBeVisible();
	await commandDialog.locator('textarea').fill('exit 1');
	await commandDialog.getByRole('button', { name: 'Submit' }).click();
	await expect(firstNodeInlineCommandEditor).toHaveValue('exit 1');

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

	await expect(firstNode.locator('.status').filter({ hasText: 'Error' })).toBeVisible({
		timeout: 8000
	});
	await expect(secondNode.locator('.status').filter({ hasText: 'Failed Upstream' })).toBeVisible({
		timeout: 8000
	});
	await expect(thirdNode.locator('.status').filter({ hasText: 'Success' })).toBeVisible({
		timeout: 8000
	});
});

test('correctly targets a different repo when the node settings is set to do so', async ({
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
	await page.keyboard.press('n');

	await expect(page.locator('.node[data-node-id]')).toHaveCount(1);

	const node = page.locator('.node[data-node-id]').first();
	const nodeId = await node.getAttribute('data-node-id');

	if (!nodeId) {
		throw new Error('Could not resolve node id for build log test');
	}

	const nodeSettingsButton = node.getByRole('button', { name: 'Open node settings' });
	await nodeSettingsButton.click();

	await expect(page).toHaveURL(/\/settings\/project\/\d+\/node\/[^/]+$/);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	const formInputs = page.locator('form input[type="text"]');
	await formInputs.nth(1).fill('RonanQuigley');
	await formInputs.nth(2).fill('main');
	await formInputs.nth(3).fill('demo-repo'); // a new repo

	const submitResponsePromise = page.waitForResponse((response) => {
		return response.url().includes('/api/node') && response.request().method() === 'PUT';
	});

	await page.getByRole('button', { name: 'Submit' }).click();
	await submitResponsePromise;

	page.once('dialog', (dialog) => dialog.accept());

	await page.goto(`/graph/${page.url().split('/').at(-3)}`);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	const nodeOnGraph = page.locator('.node[data-node-id]').first();
	const inlineCommandEditor = nodeOnGraph.getByPlaceholder('Command');
	await inlineCommandEditor.click();

	const commandDialog = page.getByRole('dialog');
	await expect(commandDialog).toBeVisible();

	await commandDialog.locator('textarea').fill('cat test.sh');
	await commandDialog.getByRole('button', { name: 'Submit' }).click();
	await expect(inlineCommandEditor).toHaveValue('cat test.sh');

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

	await nodeOnGraph.getByRole('link', { name: 'Build History' }).click();
	await expect(page).toHaveURL(/\/graph\/\d+\/node\/[^/]+\/builds$/);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	const buildRow = page.locator('.build-table tbody tr').first();
	await expect(buildRow).toBeVisible({ timeout: 10000 });
	await buildRow.locator('a').first().click();

	await expect(page).toHaveURL(/\/builds\/[^/]+$/);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	await expect(page.getByTestId('log-viewer')).toContainText('demo-repo', { timeout: 10000 });
});

test('shows No Build History copy on hover when there are no builds', async ({ page }) => {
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

	await expect(node.locator('.outer')).toHaveCSS('opacity', '0');

	await node.hover();

	await expect(node.locator('.status').filter({ hasText: 'No Build History' })).toBeVisible({
		timeout: 3000
	});

	// mostly using this to just wait for it to be visible to the human eye; this test can pass without waiting for this, but that's just confusing
	// as it's moving too fast
	await expect(node.locator('.outer')).toHaveCSS('opacity', '1', {
		timeout: 5000
	});

	await page.mouse.move(1, 1); // move top left

	// should then disappear when no longer hovering on the node
	await expect(node.locator('.outer')).toHaveCSS('opacity', '0', {
		timeout: 10000
	});
});

test('navigates back to the homepage via the Back to Homepage link', async ({ page }) => {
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

	await page.getByRole('link', { name: 'Back to Homepage' }).click();

	await expect(page).toHaveURL(/\/$/);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');
	await expect(page.getByRole('heading', { name: 'Autograph' })).toBeVisible();
});

test('navigates back to the graph page from build history via the Back to Graph link', async ({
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

	const graphUrl = page.url();

	await page.mouse.move(300, 250);
	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(1);

	const node = page.locator('.node[data-node-id]').first();
	await node.getByRole('link', { name: 'Build History' }).click();
	await expect(page).toHaveURL(/\/graph\/\d+\/node\/[^/]+\/builds$/);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	await page.getByRole('link', { name: 'Back to Graph' }).click();

	await expect(page).toHaveURL(graphUrl);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');
	await expect(page.locator('#viewport')).toBeVisible();
});

test('navigates back to build history from the build log details page', async ({ page }) => {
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

	await page.mouse.move(300, 250);
	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(1);

	const node = page.locator('.node[data-node-id]').first();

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
	const buildHistoryUrl = page.url();
	await buildRow.locator('a').first().click();

	await expect(page).toHaveURL(/\/builds\/[^/]+$/);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	await page.getByRole('link', { name: 'Back to Build History' }).click();

	await expect(page).toHaveURL(buildHistoryUrl);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');
});

test('navigates back to the graph from the build log details page', async ({ page }) => {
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

	const graphUrl = page.url();

	await page.mouse.move(300, 250);
	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(1);

	const node = page.locator('.node[data-node-id]').first();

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

	await page.getByRole('link', { name: 'Back to Graph' }).click();

	await expect(page).toHaveURL(graphUrl);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');
	await expect(page.locator('#viewport')).toBeVisible();
});

test('pre-configured environment variables are available in the build container', async ({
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

	await page.mouse.move(300, 250);
	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(1);

	const node = page.locator('.node[data-node-id]').first();
	const inlineCommandEditor = node.getByPlaceholder('Command');
	await inlineCommandEditor.click();

	const commandDialog = page.getByRole('dialog');
	await expect(commandDialog).toBeVisible();
	await expect(commandDialog.locator('textarea')).toBeVisible();
	await commandDialog.locator('textarea').fill(
		'echo "RID=$AG_PIPELINE_RUN_ID" && echo "RCNT=$AG_PIPELINE_RUN_COUNTER" && echo "BID=$AG_NODE_BUILD_ID" && echo "BCNT=$AG_NODE_BUILD_COUNTER" && echo "DS=$AG_DOCKER_SOCKET" && echo "SHA=$COMMIT_SHA"'
	);
	await commandDialog.getByRole('button', { name: 'Submit' }).click();
	await expect(inlineCommandEditor).toHaveValue(
		'echo "RID=$AG_PIPELINE_RUN_ID" && echo "RCNT=$AG_PIPELINE_RUN_COUNTER" && echo "BID=$AG_NODE_BUILD_ID" && echo "BCNT=$AG_NODE_BUILD_COUNTER" && echo "DS=$AG_DOCKER_SOCKET" && echo "SHA=$COMMIT_SHA"'
	);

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

	const logViewer = page.getByTestId('log-viewer');
	await expect(logViewer).toContainText(/RID=.+/, { timeout: 10000 });
	await expect(logViewer).toContainText(/RCNT=.+/, { timeout: 5000 });
	await expect(logViewer).toContainText(/BID=.+/, { timeout: 5000 });
	await expect(logViewer).toContainText(/BCNT=.+/, { timeout: 5000 });
	await expect(logViewer).toContainText(/DS=.+/, { timeout: 5000 });
	await expect(logViewer).toContainText(/SHA=.+/, { timeout: 5000 });
});

test('counter environment variables increment to 2 after two consecutive builds', async ({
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

	await page.mouse.move(300, 250);
	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(1);

	const node = page.locator('.node[data-node-id]').first();
	const inlineCommandEditor = node.getByPlaceholder('Command');
	await inlineCommandEditor.click();

	const commandDialog = page.getByRole('dialog');
	await expect(commandDialog).toBeVisible();
	await expect(commandDialog.locator('textarea')).toBeVisible();
	await commandDialog.locator('textarea').fill(
		'echo "RCNT=$AG_PIPELINE_RUN_COUNTER" && echo "BCNT=$AG_NODE_BUILD_COUNTER"'
	);
	await commandDialog.getByRole('button', { name: 'Submit' }).click();
	await expect(inlineCommandEditor).toHaveValue(
		'echo "RCNT=$AG_PIPELINE_RUN_COUNTER" && echo "BCNT=$AG_NODE_BUILD_COUNTER"'
	);

	const firstTriggerPromise = page.waitForResponse((response) => {
		return (
			response.url().includes('/api/builds/trigger') &&
			response.request().method() === 'POST' &&
			response.status() === 202
		);
	});

	await page.click('#viewport', { button: 'right' });
	await page.getByRole('button', { name: 'Trigger Build' }).click();
	await firstTriggerPromise;

	const secondTriggerPromise = page.waitForResponse((response) => {
		return (
			response.url().includes('/api/builds/trigger') &&
			response.request().method() === 'POST' &&
			response.status() === 202
		);
	});

	await page.click('#viewport', { button: 'right' });
	await page.getByRole('button', { name: 'Trigger Build' }).click();
	await secondTriggerPromise;

	await node.getByRole('link', { name: 'Build History' }).click();
	await expect(page).toHaveURL(/\/graph\/\d+\/node\/[^/]+\/builds$/);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	await expect(page.locator('.build-table tbody tr')).toHaveCount(2, { timeout: 15000 });

	const firstBuildRow = page.locator('.build-table tbody tr').first();
	await expect(
		firstBuildRow.filter({ hasText: 'Node Completed Successfully' })
	).toBeVisible({ timeout: 15000 });

	await firstBuildRow.locator('a').first().click();

	await expect(page).toHaveURL(/\/builds\/[^/]+$/);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	const logViewer = page.getByTestId('log-viewer');
	await expect(logViewer).toContainText('RCNT=2', { timeout: 10000 });
	await expect(logViewer).toContainText('BCNT=2', { timeout: 5000 });
});

test('AG_PIPELINE_RUN_COUNTER is consistent across chained nodes in the same pipeline run', async ({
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

	await page.mouse.move(300, 250);
	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(1);

	await page.mouse.move(900, 250);
	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(2);

	const firstNode = page.locator('.node[data-node-id]').nth(0);
	const secondNode = page.locator('.node[data-node-id]').nth(1);

	const outputConnector = firstNode.locator(
		'[data-interaction-type="connector"][data-connector-type="output"]'
	);
	const inputConnector = secondNode.locator(
		'[data-interaction-type="connector"][data-connector-type="input"]'
	);

	const outputBox = await outputConnector.boundingBox();
	const inputBox = await inputConnector.boundingBox();

	if (!outputBox || !inputBox) {
		throw new Error('Could not resolve connector positions for counter consistency test');
	}

	await page.mouse.move(outputBox.x + outputBox.width / 2, outputBox.y + outputBox.height / 2);
	await page.mouse.down();
	await page.mouse.move(inputBox.x + inputBox.width / 2, inputBox.y + inputBox.height / 2, {
		steps: 12
	});
	await page.mouse.up();

	await expect(page.locator('#svg-portal path.cord-line')).toHaveCount(1);

	const firstNodeId = await firstNode.getAttribute('data-node-id');
	const secondNodeId = await secondNode.getAttribute('data-node-id');

	if (!firstNodeId || !secondNodeId) {
		throw new Error('Could not resolve node ids for counter consistency test');
	}

	const command = 'echo "RCNT=$AG_PIPELINE_RUN_COUNTER"';

	const firstNodeEditor = firstNode.getByPlaceholder('Command');
	await firstNodeEditor.click();

	let commandDialog = page.getByRole('dialog');
	await expect(commandDialog).toBeVisible();
	await expect(commandDialog.locator('textarea')).toBeVisible();
	await commandDialog.locator('textarea').fill(command);
	await commandDialog.getByRole('button', { name: 'Submit' }).click();
	await expect(firstNodeEditor).toHaveValue(command);

	const secondNodeEditor = secondNode.getByPlaceholder('Command');
	await secondNodeEditor.click();

	commandDialog = page.getByRole('dialog');
	await expect(commandDialog).toBeVisible();
	await expect(commandDialog.locator('textarea')).toBeVisible();
	await commandDialog.locator('textarea').fill(command);
	await commandDialog.getByRole('button', { name: 'Submit' }).click();
	await expect(secondNodeEditor).toHaveValue(command);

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

	const graphId = new URL(page.url()).pathname.split('/').pop();

	await page.goto(`/graph/${graphId}/node/${firstNodeId}/builds`);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	const firstBuildRow = page.locator('.build-table tbody tr').first();
	await expect(firstBuildRow).toBeVisible({ timeout: 10000 });
	await expect(
		firstBuildRow.filter({ hasText: 'Node Completed Successfully' })
	).toBeVisible({ timeout: 15000 });

	await firstBuildRow.locator('a').first().click();

	await expect(page).toHaveURL(/\/builds\/[^/]+$/);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	const firstLogText = await page.getByTestId('log-viewer').textContent();
	const firstMatch = firstLogText?.match(/RCNT=(\d+)/);
	if (!firstMatch) {
		throw new Error('Could not find RCNT in first node build logs');
	}
	const firstRcnt = firstMatch[1];

	await page.goto(`/graph/${graphId}/node/${secondNodeId}/builds`);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	const secondBuildRow = page.locator('.build-table tbody tr').first();
	await expect(secondBuildRow).toBeVisible({ timeout: 10000 });
	await expect(
		secondBuildRow.filter({ hasText: 'Node Completed Successfully' })
	).toBeVisible({ timeout: 15000 });

	await secondBuildRow.locator('a').first().click();

	await expect(page).toHaveURL(/\/builds\/[^/]+$/);
	await expect(page.locator('body')).toHaveAttribute('data-app-ready', 'true');

	const secondLogText = await page.getByTestId('log-viewer').textContent();
	const secondMatch = secondLogText?.match(/RCNT=(\d+)/);
	if (!secondMatch) {
		throw new Error('Could not find RCNT in second node build logs');
	}

	expect(secondMatch[1]).toBe(firstRcnt);
});

test('AG_DOCKER_SOCKET allows running docker commands inside the build container', async ({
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

	await page.mouse.move(300, 250);
	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(1);

	const node = page.locator('.node[data-node-id]').first();
	const inlineCommandEditor = node.getByPlaceholder('Command');
	await inlineCommandEditor.click();

	const commandDialog = page.getByRole('dialog');
	await expect(commandDialog).toBeVisible();
	await expect(commandDialog.locator('textarea')).toBeVisible();

	const command =
		'docker run -v $AG_DOCKER_SOCKET:/var/run/docker.sock docker:cli sh -c "docker info >/dev/null 2>&1 || exit 1"';
	await commandDialog.locator('textarea').fill(command);
	await commandDialog.getByRole('button', { name: 'Submit' }).click();
	await expect(inlineCommandEditor).toHaveValue(command);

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

	await expect(page.locator('.node .status').filter({ hasText: 'Success' })).toBeVisible({
		timeout: 30000
	});
});

test('docker compose runs successfully inside a dind container', async ({ page }) => {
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

	await page.mouse.move(300, 250);
	await page.keyboard.press('n');
	await expect(page.locator('.node[data-node-id]')).toHaveCount(1);

	const node = page.locator('.node[data-node-id]').first();
	const inlineCommandEditor = node.getByPlaceholder('Command');
	await inlineCommandEditor.click();

	const commandDialog = page.getByRole('dialog');
	await expect(commandDialog).toBeVisible();
	await expect(commandDialog.locator('textarea')).toBeVisible();

	const command =
		'DOCKER_SOCKET=$AG_DOCKER_SOCKET docker compose -f docker-compose-inception-test.yml up';
	await commandDialog.locator('textarea').fill(command);
	await commandDialog.getByRole('button', { name: 'Submit' }).click();
	await expect(inlineCommandEditor).toHaveValue(command);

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

	await expect(page.locator('.node .status').filter({ hasText: 'Success' })).toBeVisible({
		timeout: 60000
	});
});
