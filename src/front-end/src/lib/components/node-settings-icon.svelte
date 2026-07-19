<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import SettingsIcon from '$lib/icons/settings-icon.svelte';

	interface Props {
		nodeId: string;
	}

	let { nodeId }: Props = $props();

	async function navigateToNodeSettings(event: MouseEvent) {
		event.preventDefault();
		const graphId = page.params.graphId;
		await goto(`/settings/project/${graphId}/node/${nodeId}`);
	}
</script>

<button onclick={navigateToNodeSettings} class="settings" aria-label="Open node settings">
	<SettingsIcon />
</button>

<style>
	.settings {
		all: unset;
		width: 100%;
		height: 100%;
		margin: 0;
		padding: 0;
		box-sizing: border-box;
		pointer-events: auto;
		display: flex;
		align-items: center;
		justify-content: center;
		cursor: pointer;
		color: var(--color-dark-blue);
		background-color: none;
		border: 1.5px solid var(--color-black);
		border-radius: var(--rounded-corner-8);
		transition:
			background-color 160ms ease,
			box-shadow 160ms ease;
	}

	.settings:hover {
		background-color: var(--color-action-5);
	}

	.settings:focus-visible {
		outline: var(--border-width-1);
		outline-offset: var(--space-4);
	}
</style>
