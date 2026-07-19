<script lang="ts">
	/**
	 * TODO: Maybe this should just be a separate page. Scrolling through loads of git commits in a dropdown will be tedious
	 * we might want search functionality and pagination
	 */
	import { page } from '$app/state';

	import Git from './git.svelte';
	import { triggerBuild } from '$lib/api.svelte';
	import { getNodesMapContext } from '$lib/utils.svelte';
	import NodeSettingsIcon from './node-settings-icon.svelte';
	import Button from './button.svelte';
	import PlayIcon from '$lib/icons/play-icon.svelte';
	import BuildNodeIcon from '$lib/icons/build-node-icon.svelte';

	interface Props {
		nodeId: string;
		cursor: string;
		onRequestClose: () => void;
	}

	let { nodeId, onRequestClose, cursor = $bindable() }: Props = $props();

	let nodesMap = getNodesMapContext()();

	const graphId = page.params.graphId!;
	const graphName = page.data.graph.name;

	let nodeName = $derived(nodesMap.get(nodeId)?.name ?? '');

	let isDropdownOpen = $state(false);

	async function onRun(commitRef: string) {
		if (!commitRef) {
			throw new Error('No commit ref provided, unable to trigger the build');
		}

		let original = $state.snapshot(cursor);

		cursor = 'wait';

		const response = await triggerBuild({
			commitRef: commitRef,
			tailEndNodeId: nodeId,
			graphId: page.params.graphId,
			graphName: graphName,
			nodes: nodesMap
		});
		if (response.status === 401) {
			alert(
				'A build cannot be triggerred. You either need to enable the use of local repos or add a github token in the global settings page'
			);
		} else if (response.status != 202) {
			alert(`${await response.text()}`);
		}
		cursor = original;

		onRequestClose();
	}

	function mouseClicks(event: MouseEvent) {
		const target = event.target as HTMLElement;
		if (['canvas', 'viewport'].includes(target.id)) {
			onRequestClose();
		}
	}

	function keyDown(event: KeyboardEvent) {
		if (event.key === 'Escape' && !isDropdownOpen) {
			event.preventDefault();
			onRequestClose();
		}
	}
</script>

<svelte:window onkeydown={keyDown} onclick={mouseClicks} oncontextmenu={mouseClicks} />

<div
	id="git-dialog"
	class="git-dialog force-allow-highlight"
	role="dialog"
	aria-modal="true"
	aria-labelledby="git-dialog-title"
	tabindex="-1"
>
	<div class="git-dialog-topbar">
		<div class="git-dialog-titleGroup">
			<div class="git-dialog-titleIcon">
				<BuildNodeIcon />
			</div>
			<h3 id="git-dialog-title">
				{nodeName ? `Build Node: ${nodeName}` : 'Build Node'}
			</h3>
		</div>
		<div class="git-dialog-settings">
			<NodeSettingsIcon {nodeId} />
		</div>
	</div>

	<div class="git-dialog-body">
		<p class="git-dialog-description">
			Builds the currently selected and all upstream parent nodes.
		</p>
		<Git {graphId} {nodeId}>
			{#snippet children({ commitRef })}
				<div class="git-dialog-footer">
					<Button variant="tertiary" onclick={onRequestClose}>Esc to close</Button>
					<Button variant="primary" onClick={() => onRun(commitRef)}>
						<div class="git-dialog-playIcon">
							<PlayIcon />
						</div>
						<span>Run Build</span>
					</Button>
				</div>
			{/snippet}
		</Git>
	</div>
</div>

<style>
	.git-dialog {
		text-overflow: ellipsis;
		overflow: visible;
		cursor: auto;
		position: fixed;
		top: 50%;
		left: 50%;
		transform: translate(-50%, -50%);
		display: flex;
		flex-direction: column;
		width: 50vw;
		min-width: 600px;
		max-width: 900px;
		box-sizing: border-box;
		background: var(--background-color);
		border-radius: 18px;
		box-shadow: var(--box-shadow);
		border: 1px solid color-mix(in srgb, var(--color-black) 12%, transparent);
		pointer-events: auto;
		z-index: 1000;
	}

	.git-dialog-topbar {
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding: 18px;
		border-bottom: 1px solid color-mix(in srgb, var(--color-black) 8%, transparent);
	}

	.git-dialog-titleGroup {
		display: inline-flex;
		align-items: center;
		gap: var(--space-8);
	}

	.git-dialog-title {
		margin: 0;
		font-size: var(--font-size-16);
		font-family: var(--font-body);
		font-weight: 700;
	}

	.git-dialog-titleIcon {
		width: 16px;
		height: 16px;
		flex-shrink: 0;
	}

	.git-dialog-body {
		display: grid;
		gap: 18px;
		padding: 22px;
	}

	.git-dialog-description {
		margin: 0;
		font-size: var(--font-size-16);
		line-height: 1.45;
		color: color-mix(in srgb, var(--color-black) 72%, transparent);
	}

	.git-dialog-footer {
		display: flex;
		align-items: center;
		gap: var(--space-12);
	}

	.git-dialog-settings {
		flex-shrink: 0;
		width: 45px;
		height: 45px;
	}

	.git-dialog-hint {
		border: none;
		background: transparent;
		padding: 0;
		color: color-mix(in srgb, var(--color-black) 70%, transparent);
		font-size: 15px;
		font-weight: 600;
		cursor: pointer;
		margin-left: auto;
	}

	.git-dialog-button {
		min-width: 136px;
		height: 46px;
		padding: 0 16px;
		border-radius: var(--rounded-corner-12);
		font-size: var(--font-size-16);
		font-weight: 700;
		flex-shrink: 0;
	}

	.git-dialog-playIcon {
		width: 16px;
		height: 16px;
		flex-shrink: 0;
	}
</style>
