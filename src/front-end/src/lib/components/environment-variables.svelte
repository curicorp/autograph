<script lang="ts">
	import type { EnvVars } from '$lib/app';
	import { ALPHANUMERIC_WITH_UNDERSCORE_REGEX } from '$lib/constants';
	import Button from './button.svelte';
	import Divider from './divider.svelte';
	import Input from './input.svelte';

	interface Props {
		envVars: EnvVars;
		invalidEnvVars: boolean;
	}

	let { envVars = $bindable(), invalidEnvVars = $bindable() }: Props = $props();

	let invalidEnvVarKeys = $derived.by(() => {
		let keyCounts = new Map<string, number>();
		let invalidKeys = new Set<string>();
		for (const envVar of envVars) {
			const normalizedKey = envVar.key.trim();

			if (normalizedKey === '') {
				invalidKeys.add(normalizedKey);
				continue;
			}

			// only alphanumeric characters or underscores are allowed
			if (normalizedKey.search(ALPHANUMERIC_WITH_UNDERSCORE_REGEX) === -1) {
				invalidKeys.add(normalizedKey);
				continue;
			}

			keyCounts.set(normalizedKey, (keyCounts.get(normalizedKey) ?? 0) + 1);
			if (keyCounts.get(normalizedKey)! > 1) {
				invalidKeys.add(normalizedKey);
			}
		}

		return invalidKeys;
	});

	$effect(() => {
		if (invalidEnvVarKeys.size > 0) {
			invalidEnvVars = true;
		} else {
			invalidEnvVars = false;
		}
	});

	function addEnvVar() {
		envVars = [...envVars, { key: '', value: '', isSecret: false }];
	}

	function removeEnvVar(index: number) {
		envVars = envVars.filter((_, i) => i !== index);
	}

	function handleSecretCheck(event: Event, index: number) {
		const target = event.target as HTMLInputElement;
		if (target.checked) {
			envVars[index].isSecret = true;
		} else {
			envVars[index].isSecret = false;
		}
	}

	function isInvalidKey(key: string) {
		const normalizedKey = key.trim();
		return invalidEnvVarKeys.has(normalizedKey);
	}
</script>

<header class="environment-vars-header">
	<h2 id="environment-vars-title">Environment Variables</h2>
	<p>
		Only alphanumeric and underscore characters are permitted in environment variable keys. Empty
		values are allowed.
		<br />When the same environment variable key is applied at the global and project level, the
		project level key takes precedence.
	</p>
</header>

<section class="environment-vars-group" aria-labelledby="environment-vars-title">
	<div id="environment-vars">
		<table>
			<thead>
				<tr>
					<th>Key</th>
					<th>Value</th>
					<th style="width: 5%">Secret?</th>
					<th style="width: 20%"></th>
				</tr>
			</thead>
			<tbody>
				{#each envVars as envVar, index}
					<tr>
						<td>
							<Input
								hideOverlay
								bind:value={envVar.key}
								placeholder="KEY"
								invalid={isInvalidKey(envVar.key)}
								aria-label={`Environment variable key ${envVar.key}`}
							/>
						</td>
						<td>
							<Input
								hideOverlay
								bind:value={envVar.value}
								placeholder="value"
								type={envVars[index].isSecret ? 'password' : 'text'}
								aria-label={`Environment variable value ${envVar.value}`}
							/>
						</td>
						<td>
							<Input
								hideOverlay
								type="checkbox"
								checked={envVars[index].isSecret}
								aria-label={`Environment variable secret for ${envVar.key}}`}
								onClick={(event) => handleSecretCheck(event, index)}
							/>
						</td>
						<td>
							<Button
								variant="secondary"
								type="button"
								onClick={() => removeEnvVar(index)}
								width="96px"
								height="32px">Remove</Button
							>
						</td>
					</tr>
				{/each}
				<tr>
					<td> </td>
					<td> </td>
					<td></td>
					<td>
						<Button variant="primary" type="button" onClick={addEnvVar} width="96px" height="32px"
							>Add</Button
						>
					</td>
				</tr>
			</tbody>
		</table>
	</div>
</section>

<style>
	.environment-vars-group {
		display: flex;
		flex-direction: column;
		gap: var(--space-12);
	}

	.environment-vars-header {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}

	.environment-vars-header h2 {
		margin: 0;
	}

	.environment-vars-header p {
		margin: 0;
		color: var(--color-black);
		font-size: var(--font-size-14);
		line-height: 1.45;
	}

	#environment-vars {
		display: flex;
		flex-direction: column;
		gap: var(--space-16);
		overflow-x: auto;
		background: color-mix(in srgb, var(--color-white) 100%, transparent);
	}

	#environment-vars table {
		width: 100%;
		min-width: 680px;
		border-collapse: collapse;
		overflow: hidden;
		border: 1px solid var(--color-black);
		table-layout: fixed;
	}

	#environment-vars table,
	#environment-vars thead,
	#environment-vars tbody {
		box-sizing: border-box;
	}

	#environment-vars th,
	#environment-vars td {
		padding: var(--space-8);
		text-align: left;
		border-bottom: 1px solid var(--color-black);
		font-size: var(--font-size-14);
	}

	#environment-vars th {
		font-weight: 700;
	}

	#environment-vars tr:last-child td {
		border-bottom: none;
	}

	#environment-vars td:last-child {
		text-align: center;
	}

	:global(.remove-env-var-button),
	:global(.add-env-var-button) {
		background-color: var(--color-yellow);
	}

	h3 {
		text-decoration: underline;
	}
</style>
