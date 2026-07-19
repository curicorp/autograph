<script lang="ts">
	import type {
		GraphMap,
		GraphMetadataRequestResponse,
		CreateGraphRequest,
		RepoFieldValidationResult,
		GraphMetadata
	} from '../app';
	import { goto } from '$app/navigation';
	import ProjectSettingsForm from './settings-form.svelte';
	import { deleteGraphs, createGraph } from '$lib/api.svelte';
	import { SvelteMap, SvelteSet } from 'svelte/reactivity';
	import Button from './button.svelte';
	import Link from './link.svelte';
	let graphName: string = $state('');
	let organisation: string = $state('');
	let branch: string = $state('');
	let repository: string = $state('');
	let invalidGitConfig = $state(false);
	let shallowClone: boolean = $state(false);
	let cloneSubmodules: boolean = $state(false);
	const createGraphFormId = 'create-graph-form';

	interface Props {
		graphs: GraphMetadataRequestResponse;
	}

	let { graphs }: Props = $props();

	let dialog = $state<HTMLDialogElement>();
	let confirmationDialog = $state<HTMLDialogElement>();

	let selectedGraphs = $state(new SvelteSet<string>());

	let showConfirmation = $state(false);

	let graphData = new SvelteMap<string, GraphMetadata>(Object.entries(graphs));
	let selectedGraphCount = $derived(selectedGraphs.size);
	let hasGraphs = $derived(graphData.size > 0);
	let hasSelection = $derived(selectedGraphCount > 0);

	let repoFieldValidation = $derived.by<RepoFieldValidationResult>(() => {
		const allFourSet = graphName && organisation && repository && branch;
		if (allFourSet) {
			return {
				valid: true,
				fieldsToFillIn: []
			};
		}

		const invalidFields = [
			{ key: 'name', value: graphName },
			{ key: 'organisation', value: organisation },
			{ key: 'repository', value: repository },
			{ key: 'branch', value: branch }
		].reduce<RepoFieldValidationResult>(
			(accumulator, current) => {
				if (!current.value) {
					accumulator.fieldsToFillIn.push(current.key);
				}
				return accumulator;
			},
			{ valid: false, fieldsToFillIn: [] }
		);

		return invalidFields;
	});

	$effect(() => {
		if (!confirmationDialog) {
			return;
		}

		if (showConfirmation && !confirmationDialog.open) {
			confirmationDialog.showModal();
		}

		if (!showConfirmation && confirmationDialog.open) {
			confirmationDialog.close();
		}
	});

	function handleCheckboxThing(event: Event, graphId: string) {
		event.preventDefault();
		const target = event.target as HTMLInputElement;
		if (target.checked) {
			selectedGraphs.add(graphId);
		} else {
			selectedGraphs.delete(graphId);
		}
		selectedGraphs = selectedGraphs;
	}

	function handleAllGraphs(event: Event) {
		const target = event.target as HTMLInputElement;
		if (target.checked) {
			for (const [graphId] of graphData.entries()) {
				selectedGraphs.add(graphId);
			}
		} else {
			selectedGraphs.clear();
		}
	}

	async function openDialogModal() {
		dialog!.showModal();
	}

	function closeDialogModal() {
		dialog!.close();
	}

	function confirmDeleteSelected() {
		showConfirmation = true;
	}

	async function handleDeleteSelected() {
		await deleteGraphs([...selectedGraphs]);
		for (const graphId of selectedGraphs) {
			graphData.delete(graphId);
		}
		selectedGraphs.clear();
		showConfirmation = false;
	}

	function handleConfirmationClose() {
		showConfirmation = false;
	}

	async function handleCreateGraph(event: Event) {
		event.preventDefault();
		if (invalidGitConfig) {
			return;
		}

		const payload: CreateGraphRequest = {
			[graphName]: {
				name: graphName,
				gitSettings: {
					organisation: organisation,
					branch: branch,
					repository: repository,
					shallowClone: shallowClone,
					cloneSubmodules: cloneSubmodules
				},
				nodes: []
			}
		};

		const response = await createGraph(payload);

		if (response.ok) {
			dialog!.close();
			const { [graphName]: id } = await response.json();
			await goto(`/graph/${id}`);
		} else {
			// TODO Handle error case
			throw new Error('Failed to create graph');
		}
	}
</script>

<div class="project-index-page">
	<div class="top-page">
		<header class="project-index-header">
			<h1>Autograph</h1>
		</header>
		<div class="top-page-ctas">
			<Button onClick={openDialogModal} variant="primary" width="136px" height="40px"
				>New Graph</Button
			>
			<Button
				disabled={!hasSelection}
				onClick={confirmDeleteSelected}
				variant="primary"
				width="148px"
				height="40px">Delete Selected</Button
			>
			<!-- <Button
				disabled={!hasSelection}
				onClick={() => selectedGraphs.clear()}
				variant="secondary"
				width="148px"
				height="40px">Clear Selection</Button
			> -->
			<Link href="/settings/global">Global Settings</Link>
		</div>
	</div>

	<dialog class="create-graph-dialog" bind:this={dialog}>
		<div class="dialog-content">
			<div class="dialog-title">
				<h2>New Graph</h2>
			</div>
			<ProjectSettingsForm
				id={createGraphFormId}
				variant="project"
				bind:graphName
				bind:organisation
				bind:branch
				bind:repository
				bind:shallowClone
				bind:cloneSubmodules
				{repoFieldValidation}
				handleFormSubmit={handleCreateGraph}
			/>
			<div class="dialog-actions">
				<button class="dialog-hint" type="button" onclick={closeDialogModal}>Esc to close</button>
				<Button onClick={closeDialogModal} variant="secondary" width="128px" height="40px"
					>Cancel</Button
				>
				<Button
					disabled={!repoFieldValidation.valid}
					form={createGraphFormId}
					type="submit"
					variant="primary"
					width="148px"
					height="40px">Submit</Button
				>
			</div>
		</div>
	</dialog>

	<dialog
		class="confirm-delete-dialog"
		bind:this={confirmationDialog}
		oncancel={handleConfirmationClose}
		onclose={handleConfirmationClose}
	>
		<div class="dialog-content">
			<div class="dialog-title">
				<h2>Graph Deletion</h2>
				<p>
					Delete {selectedGraphCount}
					{selectedGraphCount === 1 ? 'graph' : 'graphs'}? This cannot be undone.
				</p>
			</div>
			<div class="dialog-actions">
				<button class="dialog-hint" type="button" onclick={handleConfirmationClose}
					>Esc to close</button
				>
				<Button onClick={handleConfirmationClose} variant="secondary" width="128px" height="40px"
					>Cancel</Button
				>
				<Button onClick={handleDeleteSelected} variant="primary" width="148px" height="40px"
					>Delete</Button
				>
			</div>
		</div>
	</dialog>

	<section class="project-table-card" aria-labelledby="project-table-title">
		<div class="table-header">
			<!-- <div>
				<h2 id="project-table-title">Graphs</h2>
				<p>
					{graphData.size}
					{graphData.size === 1 ? 'project' : 'projects'}
				</p>
			</div> -->
		</div>

		<div class="table-scroll">
			<table class="graph-table">
				<thead>
					<tr>
						<th class="selection-cell" scope="col">
							{#if hasGraphs}
								<input
									type="checkbox"
									aria-label="Select all graphs"
									checked={selectedGraphCount === graphData.size}
									onclick={handleAllGraphs}
								/>
							{/if}
						</th>
						<th scope="col">Graph ID</th>
						<th scope="col">Graph Name</th>
						<th scope="col">Date Created</th>
						<th scope="col">Date Modified</th>
						<th scope="col"></th>
					</tr>
				</thead>
				<tbody>
					{#if hasGraphs}
						{#each graphData.entries() as [graphId, graphBody]}
							<tr>
								<td class="selection-cell">
									<input
										type="checkbox"
										aria-label={`Select graph ${graphId}`}
										checked={selectedGraphs.has(graphId)}
										onchange={(event) => handleCheckboxThing(event, graphId)}
									/>
								</td>
								<td title={graphId}>{graphId}</td>
								<td>
									<a
										class="project-link"
										href="/graph/{graphId}"
										data-sveltekit-preload-data="hover"
									>
										{graphBody.name}
									</a>
								</td>
								<td
									>{new Date(graphBody.dateCreated).toLocaleString('en-GB', {
										day: 'numeric',
										month: 'short',
										hour: '2-digit',
										minute: '2-digit',
										year: 'numeric'
									})}</td
								>
								<td
									>{new Date(graphBody.dateModified).toLocaleString('en-GB', {
										day: 'numeric',
										month: 'short',
										hour: '2-digit',
										minute: '2-digit',
										year: 'numeric'
									})}</td
								>
								<td>
									<Link href={`/settings/project/${graphId}`}>Graph Settings</Link>
								</td>
							</tr>
						{/each}
					{:else}
						<tr>
							<td class="empty-state" colspan="6">Click New Graph to Create Your First Project</td>
						</tr>
					{/if}
				</tbody>
			</table>
		</div>
	</section>
</div>

<style>
	dialog::backdrop {
		background-color: color-mix(in srgb, var(--color-black) 46%, transparent);
	}

	dialog {
		width: min(880px, calc(100% - 24px));
		max-height: min(840px, calc(100vh - 48px));
		padding: 0;
		background: var(--color-white);
		color: var(--color-black);
		border: 1px solid color-mix(in srgb, var(--color-black) 12%, transparent);
		border-radius: var(--rounded-corner-16);
		box-shadow: var(--box-shadow);
		overflow: auto;
	}

	.confirm-delete-dialog {
		width: min(480px, calc(100vw - 48px));
		max-height: none;
	}

	.create-graph-dialog {
		background: var(--color-warm-white);
	}

	.dialog-content {
		display: flex;
		flex-direction: column;
		gap: var(--space-24);
		padding: var(--space-24);
	}

	.dialog-title {
		display: flex;
		flex-direction: column;
		gap: var(--space-8);
	}

	.dialog-title h2 {
		margin: 0;
	}

	.dialog-title p {
		margin: 0;
		color: color-mix(in srgb, var(--color-black) 72%, transparent);
		font-size: var(--font-size-14);
	}

	.dialog-actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-12);
	}

	.dialog-hint {
		margin-right: auto;
		padding: 0;
		border: none;
		background: transparent;
		color: color-mix(in srgb, var(--color-black) 70%, transparent);
		font-size: var(--font-size-14);
		font-weight: 600;
		cursor: pointer;
	}

	.project-index-page {
		min-height: 100vh;
		padding: var(--space-48) 0;
		background: var(--color-white);
		color: var(--color-black);
		pointer-events: all;
		box-sizing: border-box;
	}

	.top-page,
	.project-table-card {
		width: min(1120px, calc(100% - 24px));
		margin: 0 auto;
	}

	.top-page {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-start;
		justify-content: space-between;
		gap: var(--space-24);
		margin-bottom: var(--space-32);
	}

	.project-index-header {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}

	.project-index-header h1 {
		margin: 0;
	}

	.table-header p,
	.confirm-delete-dialog p {
		margin: 0;
		color: color-mix(in srgb, var(--color-black) 72%, transparent);
		font-size: var(--font-size-14);
	}

	.top-page-ctas {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: flex-end;
		gap: var(--space-16);
	}

	.project-table-card {
		box-sizing: border-box;
	}

	.table-header {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-start;
		justify-content: space-between;
		gap: var(--space-16);
		margin-bottom: var(--space-16);
	}

	.table-header h2 {
		margin: 0;
	}

	.table-scroll {
		overflow-x: auto;
	}

	.graph-table {
		width: 100%;
		min-width: 860px;
		border-collapse: collapse;
		overflow: hidden;
		border: 1px solid var(--color-black);
		background: color-mix(in srgb, var(--color-yellow) 10%, transparent);
		font-size: var(--font-size-14);
	}

	.graph-table,
	.graph-table thead,
	.graph-table tbody {
		box-sizing: border-box;
	}

	th,
	td {
		max-width: 220px;
		padding: var(--space-8);
		text-align: left;
		vertical-align: middle;
		border-bottom: 1px solid var(--color-black);
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	th {
		font-weight: 700;
	}

	tr:last-child td {
		border-bottom: none;
	}

	.selection-cell {
		width: 44px;
		max-width: 44px;
	}

	.selection-cell input {
		width: 18px;
		height: 18px;
	}

	.project-link {
		color: var(--color-dark-blue);
		font-weight: 700;
		text-decoration: none;
	}

	.project-link:hover {
		text-decoration: underline;
	}

	.empty-state {
		padding: var(--space-12);
		color: color-mix(in srgb, var(--color-black) 68%, transparent);
		text-align: center;
		font-family: var(--font-handwrite);
		font-size: var(--font-size-20);
	}

	p {
		margin: 0;
	}

	h1 {
		font-family: var(--font-handwrite);
		text-decoration: underline;
		text-transform: uppercase;
	}
</style>
