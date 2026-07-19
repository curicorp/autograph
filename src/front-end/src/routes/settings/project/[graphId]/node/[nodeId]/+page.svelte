<script lang="ts">
	import SettingsForm from '$lib/components/settings-form.svelte';
	import type { NodeSettings, RepoFieldValidationResult } from '$lib/app';
	import { createNode } from '$lib/api.svelte';
	import Button from '$lib/components/button.svelte';
	import Divider from '$lib/components/divider.svelte';

	interface Props {
		data: NodeSettings;
	}

	let { data }: Props = $props();

	let graphName = $state(data.name);
	let organisation = $state(data.gitSettings.organisation);
	let branch = $state(data.gitSettings.branch);
	let repository = $state(data.gitSettings.repository);
	let shallowClone = $state(data.gitSettings.shallowClone);
	let cloneSubmodules = $state(data.gitSettings.cloneSubmodules);
	const nodeSettingsFormId = 'node-settings-form';

	let repoFieldValidation = $derived.by<RepoFieldValidationResult>(() => {
		const allThreeSet = organisation && repository && branch;
		const allThreeUndefined = !organisation && !repository && !branch;
		if (allThreeSet || allThreeUndefined) {
			return {
				valid: true,
				fieldsToFillIn: []
			};
		}

		const invalidFields = [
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

	async function handleNodeSettings(event: Event) {
		event.preventDefault();

		const payload: NodeSettings = {
			id: data.id,
			name: graphName,
			gitSettings: {
				organisation,
				branch,
				repository,
				shallowClone,
				cloneSubmodules
			}
		};

		const response = await createNode(payload);

		if (response.ok) {
			alert('Settings updated');
		} else {
			// Handle error case
			alert(`Settings not updated ${response.statusText}`);
		}
	}
</script>

<main class="node-settings-page">
	<div class="page-body">
		<header class="node-settings-header">
			<h1>Node Settings</h1>
			<h4>{data.name}</h4>
		</header>
		<Divider />

		<SettingsForm
			id={nodeSettingsFormId}
			{repoFieldValidation}
			handleFormSubmit={handleNodeSettings}
			variant="node"
			bind:graphName
			bind:organisation
			bind:branch
			bind:repository
			bind:shallowClone
			bind:cloneSubmodules
		/>

		<Divider />

		<div class="bottom-page-ctas">
			<Button
				variant="primary"
				disabled={!repoFieldValidation.valid}
				form={nodeSettingsFormId}
				type="submit"
				width="148px"
				height="40px">Submit</Button
			>
		</div>
	</div>
</main>

<style>
	.node-settings-page {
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

	.node-settings-header h1 {
		margin: 0;
	}

	.node-settings-header p {
		margin: 0;
		color: color-mix(in srgb, var(--color-black) 68%, transparent);
		font-size: var(--font-size-14);
		overflow-wrap: anywhere;
	}
</style>
