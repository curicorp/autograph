<script lang="ts">
	import { onMount } from 'svelte';
	import type { EventHandler } from 'svelte/elements';
	import Input from './input.svelte';
	import Divider from './divider.svelte';
	import type { RepoFieldValidationResult } from '$lib/app';

	interface Props {
		variant: 'project' | 'node';
		id?: string;
		handleFormSubmit: EventHandler<Event>;
		graphName: string;
		organisation: string;
		branch: string;
		repository: string;
		shallowClone?: boolean;
		cloneSubmodules?: boolean;
		children?: import('svelte').Snippet;
		repoFieldValidation: RepoFieldValidationResult;
	}

	let {
		variant,
		id,
		handleFormSubmit,
		repoFieldValidation,
		graphName = $bindable(),
		organisation = $bindable(),
		branch = $bindable(),
		repository = $bindable(),
		shallowClone = $bindable(true),
		cloneSubmodules = $bindable(false),
		children
	}: Props = $props();

	onMount(() => {
		if (variant !== 'project' && variant !== 'node') {
			alert(`Invalid variant: ${variant}`);
		}
	});
</script>

<div class="settings-form-container">
	<form {id} class="settings-form" autocomplete="off" onsubmit={handleFormSubmit}>
		<header class="section-header">
			<h2>Git Config</h2>
			<p>Configures Git CLI settings. Determine how a repository is cloned by nodes.</p>
		</header>
		<section class="settings-section" aria-labelledby="clone-options-title">
			<div class="settings-form-subsection project-details-fields">
				<div class="section-header">
					<h3>Repository Source</h3>
				</div>
				<div class="field-grid">
					<label class="field" for="settings-name">
						<Input
							id="settings-name"
							placeholder={variant === 'project' ? 'Graph Name' : 'Node Name'}
							required={variant === 'project'}
							type="text"
							pattern=".*\S+.*"
							bind:value={graphName}
							invalid={variant === 'project' &&
								repoFieldValidation?.fieldsToFillIn?.includes('name')}
						/>
					</label>

					<label class="field" for="settings-organisation">
						<Input
							id="settings-organisation"
							placeholder="Organisation"
							required={variant === 'project'}
							type="text"
							pattern=".*\S+.*"
							bind:value={organisation}
							invalid={repoFieldValidation?.fieldsToFillIn?.includes('organisation')}
						/>
					</label>

					<label class="field" for="settings-branch">
						<Input
							id="settings-branch"
							placeholder="Branch"
							required={variant === 'project'}
							type="text"
							pattern=".*\S+.*"
							bind:value={branch}
							invalid={repoFieldValidation?.fieldsToFillIn?.includes('branch')}
						/>
					</label>

					<label class="field" for="settings-repository">
						<Input
							id="settings-repository"
							placeholder="Repository"
							required={variant === 'project'}
							type="text"
							bind:value={repository}
							invalid={repoFieldValidation?.fieldsToFillIn?.includes('repository')}
						/>
					</label>
				</div>
			</div>

			<div class="settings-form-subsection clone-options-fields">
				<div class="section-header">
					<h3>Clone Behaviour</h3>
				</div>
				<div class="checkbox-row">
					<span>
						<strong>Shallow Clone</strong>
						<em>Retrieves a smaller copy of the repository by setting git's --depth flag to 1.</em>
					</span>
					<input id="settings-shallow-clone" type="checkbox" bind:checked={shallowClone} />
				</div>

				<div class="checkbox-row">
					<span>
						<strong>Clone Submodules</strong>
						<em>Include git submodules when checking out the repository.</em>
					</span>
					<input id="settings-clone-submodules" type="checkbox" bind:checked={cloneSubmodules} />
				</div>
			</div>
		</section>

		{@render children?.()}
	</form>
</div>

<style>
	.settings-form-container {
		width: 100%;
		margin: 0 auto;
	}

	.settings-form {
		display: flex;
		flex-direction: column;
		gap: var(--space-24);
	}

	.settings-section {
		display: flex;
		flex-direction: column;
		gap: var(--space-16);
		border: 1px solid var(--color-grey);
		padding: var(--space-8);
		background-color: color-mix(in srgb, var(--color-yellow) 10%, transparent);
	}

	.settings-form-subsection {
		display: flex;
		flex-direction: column;
		gap: var(--space-16);
	}

	.section-header {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}

	.section-header h2,
	.section-header h3 {
		margin: 0;
	}

	.section-header h3 {
		text-decoration: underline;
	}

	.section-header p {
		margin: 0;
		color: color-mix(in srgb, var(--color-black) 72%, transparent);
		font-size: var(--font-size-14);
	}

	.field-grid {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-16);
	}

	.field {
		display: flex;
		flex: 1 1 min(280px, 100%);
		flex-direction: column;
		gap: var(--space-8);
		color: color-mix(in srgb, var(--color-black) 82%, transparent);
		font-size: var(--font-size-14);
	}

	.checkbox-row {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: var(--space-16);
		font-size: var(--font-size-14);
	}

	.checkbox-row span {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}

	.checkbox-row em {
		color: color-mix(in srgb, var(--color-black) 68%, transparent);
		font-style: normal;
	}

	.checkbox-row input {
		flex: 0 0 auto;
		width: 18px;
		height: 18px;
		margin-top: var(--space-4);
	}

	p {
		padding: 0;
		margin: 0;
	}
</style>
