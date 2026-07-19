<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import ProjectSettingsForm from '$lib/components/settings-form.svelte';
	import { type RepoFieldValidationResult, type ProjectSettings } from '$lib/app';
	import { saveProjectSettings } from '$lib';
	import type { EnvVars } from '$lib/app';

	import EnvironmentVariables from '$lib/components/environment-variables.svelte';
	import Divider from '$lib/components/divider.svelte';
	import { deleteGraph } from '$lib/api.svelte';
	import Button from '$lib/components/button.svelte';

	interface Props {
		data: ProjectSettings;
	}

	let { data }: Props = $props();

	let envVars = $state<EnvVars>(data.envVars);

	let invalidEnvVars = $state(false);

	let organisation = $state(data.gitSettings.organisation);
	let branch = $state(data.gitSettings.branch);
	let repository = $state(data.gitSettings.repository);
	let graphName = $state(data.name);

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

	let shallowClone = $state(data.gitSettings.shallowClone);
	let cloneSubmodules = $state(data.gitSettings.cloneSubmodules);
	const projectSettingsFormId = 'project-settings-form';

	async function handleProjectSubmit(event: Event) {
		event.preventDefault();
		if (invalidEnvVars) {
			return;
		}

		try {
			await saveProjectSettings({
				name: graphName,
				gitSettings: {
					branch,
					organisation,
					repository,
					shallowClone,
					cloneSubmodules
				},
				id: data.id,
				envVars: $state.snapshot(envVars)
			});
			alert('settings saved!');
		} catch (error) {
			alert(`Failed to save Graph Settings ${error}`);
		}
	}

	let deleted = $state(false);
	let deleting = $state(false);

	let dialog: HTMLDialogElement | undefined = $state();

	async function openDialogModal() {
		dialog?.showModal();
	}

	async function deleteProject() {
		if (deleting) {
			return;
		}

		deleting = true;
		const response = await deleteGraph(page.params.graphId!);
		if (response.ok) {
			dialog?.close();
			deleted = true;
			setTimeout(() => {
				goto('/');
			}, 500);
		} else {
			deleting = false;
			alert(`Failed to delete project: ${response.statusText}`);
		}
	}

	function closeDeleteDialog() {
		dialog?.close();
	}

	function handleDeleteDialogCancel() {
		closeDeleteDialog();
	}
</script>

<main class="project-settings-page">
	<div class="page-body">
		<header class="project-settings-header">
			<h1>{data.name} - Graph Settings</h1>
		</header>

		<ProjectSettingsForm
			id={projectSettingsFormId}
			variant="project"
			handleFormSubmit={handleProjectSubmit}
			{repoFieldValidation}
			bind:graphName
			bind:organisation
			bind:branch
			bind:repository
			bind:shallowClone
			bind:cloneSubmodules
		>
			<Divider />
			<EnvironmentVariables bind:envVars bind:invalidEnvVars />
			<Divider />

			<dialog bind:this={dialog} oncancel={handleDeleteDialogCancel}>
				<div class="delete-dialog-content">
					<div>
						<h2>Delete Project</h2>
						<p>Are you sure? This cannot be undone.</p>
					</div>

					{#if deleted}
						<span class="delete-success" aria-label="Project deleted">✓</span>
					{/if}

					<div class="delete-dialog-actions">
						<button class="dialog-hint" type="button" onclick={closeDeleteDialog}
							>Esc to close</button
						>
						<Button
							variant="secondary"
							type="button"
							onClick={closeDeleteDialog}
							width="112px"
							height="40px">Cancel</Button
						>
						<Button
							variant="primary"
							type="button"
							disabled={deleting}
							onClick={deleteProject}
							width="132px"
							height="40px">Delete</Button
						>
					</div>
				</div>
			</dialog>
		</ProjectSettingsForm>
		<div class="bottom-page-ctas">
			<Button
				variant="secondary"
				type="button"
				onClick={openDialogModal}
				width="148px"
				height="40px">Delete Project</Button
			>
			<Button
				variant="primary"
				disabled={invalidEnvVars || !repoFieldValidation.valid}
				form={projectSettingsFormId}
				type="submit"
				width="148px"
				height="40px">Submit</Button
			>
		</div>
	</div>
</main>

<style>
	.project-settings-page {
		min-height: 100vh;
		padding: var(--space-48) 0;
		background: var(--color-white);
		color: var(--color-black);
		box-sizing: border-box;
	}

	.page-body {
		width: min(880px, calc(100% - 24px));
		margin: 0 auto;
		display: flex;
		flex-direction: column;
		gap: var(--space-32);
	}

	.bottom-page-ctas {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: flex-end;
		gap: var(--space-16);
	}

	.project-settings-header p {
		margin: 0;
		color: color-mix(in srgb, var(--color-black) 68%, transparent);
		font-size: var(--font-size-14);
		overflow-wrap: anywhere;
	}

	.project-settings-header h1 {
		margin: 0;
	}

	.delete-dialog-content h2 {
		margin: 0;
	}

	dialog::backdrop {
		background-color: color-mix(in srgb, var(--color-black) 46%, transparent);
	}

	dialog {
		width: min(480px, calc(100vw - 48px));
		padding: 0;
		background: var(--color-white);
		color: var(--color-black);
		border: 1px solid color-mix(in srgb, var(--color-black) 12%, transparent);
		border-radius: var(--rounded-corner-16);
		box-shadow: var(--box-shadow);
	}

	.delete-dialog-content {
		display: flex;
		flex-direction: column;
		gap: var(--space-24);
		padding: var(--space-24);
	}

	.delete-dialog-content p {
		margin: var(--space-8) 0 0;
		color: color-mix(in srgb, var(--color-black) 72%, transparent);
		font-size: var(--font-size-14);
	}

	.delete-success {
		align-self: center;
		color: var(--color-action-7);
		font-size: var(--font-size-48);
		line-height: 1;
	}

	.delete-dialog-actions {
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

	h1 {
		text-transform: capitalize;
	}
</style>
