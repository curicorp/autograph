<script lang="ts">
	import Connector from './connector.svelte';
	import { EventType, ConnectorType, NodeVisualState } from '../enums';
	import BuildLog from './build-log.svelte';
	import type { PanZoom, BuildState, CommitInfo, GraphNode, ProjectSettings } from '$lib/app';
	import {
		deleteNodeFromGraph,
		getCordsMapContext,
		getNodeFromNodeMapContext,
		getNodesMapContext,
		getRunningPipelineState
	} from '$lib/utils.svelte';
	import { getHistoryManagerFromContext } from '$lib/history-manager.svelte';
	import { NODE_HEIGHT, NODE_WIDTH } from '$lib/constants';

	import { onMount, untrack } from 'svelte';
	import { scale } from 'svelte/transition';
	import Button from './button.svelte';
	import NodeCommandInput from './node-command-input.svelte';
	import Spacer from './spacer.svelte';
	import Input from './input.svelte';
	import NodeSettingsIcon from './node-settings-icon.svelte';
	import { fetchCommits } from '$lib/api.svelte';
	import { page } from '$app/state';
	import BuildSuccessIndicator from './build-success-indicator.svelte';
	import Link from './link.svelte';
	import { Tween } from 'svelte/motion';

	interface Props {
		nodeId: string;
		commandDialogNodeId: string;
		buildDialogNodeId: string;
		onCloseCommandDialog: () => void;
		onOpenCommandDialog: (nodeId: string) => void;
		onCloseBuildDialog: () => void;
		onOpenBuildDialog: (nodeId: string) => void;
		hoveredNodeId: string;
		panZoom: PanZoom;
		isFocusedOnNodeName: boolean;
		isFocusedOnCommand: boolean;
	}

	let {
		nodeId,
		panZoom,
		commandDialogNodeId = $bindable(),
		buildDialogNodeId = $bindable(),
		onCloseCommandDialog,
		onOpenCommandDialog,
		onCloseBuildDialog,
		onOpenBuildDialog,
		hoveredNodeId = $bindable(),
		isFocusedOnNodeName = $bindable(),
		isFocusedOnCommand = $bindable()
	}: Props = $props();

	let nodesMap = getNodesMapContext()();

	let node = $derived(nodesMap.get(nodeId)!);

	const omitHyphens = nodeId.replaceAll('-', '');
	const timestampPortion = Number.parseInt(omitHyphens.slice(0, 12), 16);

	const cardColours = [
		'var(--color-action-1)',
		'var(--color-purple)',
		'var(--color-action-2)',
		'var(--color-yellow)',
		'var(--color-node-completed)',
		'var(--color-action-7)',
		'var(--color-uplifted-teal)',
		'var(--color-teal)'
	];

	const selector = timestampPortion % cardColours.length;

	let cardSpot = cardColours[selector];

	let cordsMap = getCordsMapContext()();

	let ref = $state<HTMLDivElement>();

	let inputConnectorRef = $state<HTMLDivElement>();

	let outputConnectorRef = $state<HTMLDivElement>();

	let transientBuildIndicatorState = $state<EventType | null>(null);

	let previousName = node.name;

	let builds = $derived(Array.from(node.builds.values()));
	let latestBuild = $derived(builds.at(-1));

	let opacity = new Tween(latestBuild?.status === EventType.NodeCompletedFailed ? 1 : 0);

	let commitInfo = $derived(latestBuild?.commitInfo);

	let buildId = $derived(latestBuild?.id);

	let runId = $derived(latestBuild?.pipelineExecutionId);

	let isThisNodeAHeadNode = $derived(node.connectors.input.connectedNodeIds.size === 0);
	/*
	  TODO:
			This file overcomplicated the buildState logic, we've got visual state, persistent and build state.
			Come back to this and simplify
	*/

	let liveBuildPresentation = $derived.by(() => {
		if (latestBuild?.status === EventType.NodeCancelled) {
			return {
				buildState: { isRunning: false, completed: true } as BuildState,
				indicator: {
					visualState: NodeVisualState.Cancelled,
					copy: 'Cancelled',
					persistent: false
				},
				gitSettings: node.gitSettings,
				commitInfo: commitInfo,
				buildId: buildId,
				runId: runId
			};
		}

		if (
			latestBuild?.status &&
			[EventType.NodeRunning, EventType.NodeStarted].includes(latestBuild.status)
		) {
			return {
				buildState: { isRunning: true, completed: false } as BuildState,
				indicator: {
					visualState: NodeVisualState.Running,
					copy: latestBuild.status === EventType.NodeRunning ? 'Running' : 'Starting',
					persistent: true
				},
				gitSettings: node.gitSettings,
				commitInfo: commitInfo,
				buildId: buildId,
				runId: runId
			};
		}

		if (latestBuild?.status === EventType.NodeCompletedSuccessfully) {
			return {
				buildState: { isRunning: false, completed: true } as BuildState,
				indicator: {
					visualState: NodeVisualState.Completed,
					copy: 'Success',
					persistent: false
				},
				gitSettings: node.gitSettings,
				commitInfo: commitInfo,
				buildId: buildId,
				runId: runId
			};
		}

		if (
			latestBuild &&
			[
				EventType.NodeCompletedFailed,
				EventType.NodeCompletedFailedContainerCouldNotStart,
				EventType.NodeCompletedInternalServerError
			].includes(latestBuild.status)
		) {
			return {
				buildState: { isRunning: false, completed: true } as BuildState,
				indicator: {
					visualState: NodeVisualState.Failed,
					copy: 'Error',
					persistent: true
				},
				gitSettings: node.gitSettings,
				commitInfo: commitInfo,
				buildId: buildId,
				runId: runId
			};
		}

		if (latestBuild?.status === EventType.NodeDependencyFailed) {
			return {
				buildState: { isRunning: false, completed: false } as BuildState,
				indicator: {
					visualState: NodeVisualState.BrokenUpstream,
					copy: `Failed Upstream`,
					persistent: false
				},
				gitSettings: node.gitSettings,
				commitInfo: commitInfo,
				buildId: buildId,
				runId: runId
			};
		}

		return {
			buildState: { isRunning: false, completed: false } as BuildState,
			indicator: {
				visualState: NodeVisualState.NoHistory,
				copy: `No Build History`,
				persistent: false
			},
			commitInfo: null,
			buildId: null,
			runId: null
		};
	});

	const indicatorStyles: Record<
		NodeVisualState,
		{ backgroundColor: string; top: string; color?: string }
	> = {
		[NodeVisualState.Completed]: { backgroundColor: 'var(--color-canvas)', top: '-90px' },
		[NodeVisualState.NoHistory]: { backgroundColor: 'var(--color-canvas)', top: '-50px' },
		[NodeVisualState.Running]: { backgroundColor: 'var(--color-canvas)', top: '-90px' },
		[NodeVisualState.Cancelled]: { backgroundColor: 'var(--color-canvas)', top: '-90px' },
		[NodeVisualState.Failed]: { backgroundColor: 'var(--color-canvas)', top: '-90px' },
		[NodeVisualState.DependencyFailed]: {
			backgroundColor: 'var(--color-node-failed)',
			top: '-90px'
		},
		[NodeVisualState.BrokenUpstream]: {
			backgroundColor: 'var(--color-canvas)',
			top: '-90px'
		},
		[NodeVisualState.LastKnownBuild]: {
			backgroundColor: 'var(--color-canvas)',
			top: '-90px'
		}
	};

	let indicatorStyle = $derived(indicatorStyles[liveBuildPresentation.indicator!.visualState]);

	$effect(() => {
		if (
			liveBuildPresentation?.buildState.isRunning ||
			liveBuildPresentation?.indicator.visualState === NodeVisualState.DependencyFailed ||
			liveBuildPresentation?.indicator.visualState === NodeVisualState.BrokenUpstream ||
			liveBuildPresentation?.indicator.visualState === NodeVisualState.Failed
		) {
			opacity.set(1);
		} else if (
			[NodeVisualState.Completed, NodeVisualState.NoHistory].includes(
				liveBuildPresentation.indicator.visualState
			)
		) {
			opacity.set(0, {
				delay: 2000,
				duration: 500
			});
		}
	});

	let historyManager = getHistoryManagerFromContext();

	function openBuildDialog() {
		onOpenBuildDialog(nodeId);
	}

	function onDelete() {
		if (commandDialogNodeId === node.id) {
			// I don't want undo/redo on this; if a command dialog id is open we just force close
			onCloseCommandDialog();
			// we also need to bin this from the history stack
		}
		if (buildDialogNodeId === node.id) {
			onCloseBuildDialog();
		}
		deleteNodeFromGraph(node.id, nodesMap, cordsMap, historyManager);
	}

	function onNameChange(event: Event) {
		const target = event.target as HTMLInputElement;
		const name = target.value;
		node.name = name;
	}

	function saveNodeName() {
		const oldName = previousName;
		const currentName = node.name;
		historyManager.record({
			call: () => {
				node.name = currentName;
			},
			undo: () => {
				node.name = oldName;
			}
		});
	}

	let timerId: number | null = null;

	function mouseEnter() {
		if (timerId) {
			clearTimeout(timerId);
		}

		if (
			liveBuildPresentation.indicator.visualState === NodeVisualState.Completed ||
			liveBuildPresentation.indicator.visualState === NodeVisualState.NoHistory ||
			liveBuildPresentation.indicator.visualState === NodeVisualState.Cancelled ||
			liveBuildPresentation.indicator.visualState === NodeVisualState.LastKnownBuild
		) {
			opacity.set(1, {
				delay: 0,
				duration: 200
			});
		}
		hoveredNodeId = node.id;
	}

	function mouseLeave() {
		if (
			![
				NodeVisualState.Failed,
				NodeVisualState.DependencyFailed,
				NodeVisualState.BrokenUpstream,
				NodeVisualState.Running
			].includes(liveBuildPresentation.indicator.visualState)
		) {
			opacity.set(0, {
				delay: 2000,
				duration: 500
			});
		}

		if (!isFocusedOnNodeName || !isFocusedOnCommand) {
			hoveredNodeId = '';
		}
	}

	function nodeIntroTransition(element: Element) {
		return scale(element, { duration: 220, start: 0.82, opacity: 0.2 });
	}

	onMount(() => {
		ref!.addEventListener('mouseenter', mouseEnter, {
			passive: true
		});

		ref!.addEventListener('mouseleave', mouseLeave, {
			passive: true
		});

		return () => {
			if (timerId) {
				clearTimeout(timerId);
			}
			ref!.removeEventListener('mouseenter', mouseEnter);
			ref!.removeEventListener('mouseleave', mouseLeave);
		};
	});
</script>

<div
	id={`node-${node.id}`}
	bind:this={ref}
	class="node"
	style:position="absolute"
	style:width={`${NODE_WIDTH}px`}
	style:height={`${NODE_HEIGHT}px`}
	style:transform={`translate3d(${node.coordinates.x}px, ${node.coordinates.y}px, 0px)`}
	style:background-color={'var(--color-warm-white)'}
	style:--card-spot={cardSpot}
	style:z-index={opacity.current > 0 && hoveredNodeId === node.id ? 1 : 'auto'}
	data-node-id={node.id}
	data-interaction-type="node"
	in:nodeIntroTransition
>
	<div
		class="outer"
		style:opacity={opacity.current}
		style:background-color={indicatorStyle.backgroundColor}
		style:top={indicatorStyle.top}
		style:color={indicatorStyle.color}
	>
		<div class="pill-two-line">
			<BuildSuccessIndicator
				opacity={opacity.current}
				visualState={liveBuildPresentation.indicator!.visualState}
				persistent={liveBuildPresentation.indicator!.persistent}
			/>
			<div class="pill-row-top">
				<span class="status">
					{liveBuildPresentation.indicator!.copy}
				</span>
			</div>
		</div>
		{#if liveBuildPresentation.commitInfo}
			<div>
				<span>{node.gitSettings.repository.slice(0, 10)}</span>
				<Link
					className="pill-message"
					href={`/graph/${page.params.graphId}/node/${node.id}/builds/${liveBuildPresentation.buildId}`}
				>
					{liveBuildPresentation.commitInfo.message.length > 22
						? liveBuildPresentation.commitInfo.message.slice(0, 22) + '...'
						: liveBuildPresentation.commitInfo.message}
				</Link>
			</div>
		{/if}
		{#if liveBuildPresentation.commitInfo}
			<div class="pill-row-bottom">
				<span class="pill-author">{liveBuildPresentation.commitInfo.author}</span>
				<span class="pill-date"
					>{new Date(liveBuildPresentation.commitInfo.dateCreated).toLocaleString('en-GB', {
						day: 'numeric',
						month: 'short',
						hour: '2-digit',
						minute: '2-digit',
						year: 'numeric'
					})}</span
				>
			</div>
		{/if}
	</div>

	{#if liveBuildPresentation?.runId && opacity.current > 0}
		<div class="run-id-sub-pill" style:opacity={opacity.current}>
			<span class="run-id-sub-pill-label">Run:</span>
			<span class="run-id-sub-pill-value">{liveBuildPresentation.runId.slice(0, 11)}</span>
			{#if liveBuildPresentation.commitInfo}
				<span class="run-id-sub-pill-label">Sha:</span>
				<span class="run-id-sub-pill-value">{liveBuildPresentation.commitInfo.sha.slice(0, 6)}</span
				>
			{/if}
		</div>
	{/if}
	<div class="node-name div1">
		<Input
			uppercase
			bind:value={node.name}
			onfocusin={() => {
				previousName = node.name;
				isFocusedOnNodeName = true;
			}}
			onfocusout={() => {
				saveNodeName();
				isFocusedOnNodeName = false;
			}}
			oninput={onNameChange}
			placeholder="Node Description"
		/>
	</div>
	<div class="div2">
		<NodeSettingsIcon nodeId={node.id} />
	</div>

	<div class="div3" data-interaction-type="divider"></div>

	<div class="div4">
		<Connector
			bind:ref={inputConnectorRef}
			nodeId={node.id}
			type={ConnectorType.Input}
			buildState={liveBuildPresentation.buildState}
			{panZoom}
		/>
	</div>

	<div class="div5">
		<NodeCommandInput bind:isFocusedOnCommand bind:node {onOpenCommandDialog} />
	</div>

	<div class="div6">
		<Connector
			bind:ref={outputConnectorRef}
			nodeId={node.id}
			type={ConnectorType.Output}
			buildState={liveBuildPresentation.buildState}
			{panZoom}
		/>
	</div>

	<div class="div7" data-interaction-type="divider"></div>

	<div class="div8">
		<div class="run-build-button">
			<Button
				variant="primary"
				ariaLabel="Open build dialog"
				onmouseenter={() => {
					// warm the cache
					fetchCommits(page.params.graphId!, nodeId, fetch);
				}}
				onClick={openBuildDialog}>Build Node</Button
			>
		</div>
		<Button variant="secondary" onClick={onDelete}>Delete Node</Button>
		<BuildLog nodeId={node.id} />
	</div>
</div>

<style>
	.status {
		font-weight: bold;
		min-width: 102px;
	}

	.pill-two-line {
		display: flex;
		gap: 2px;
		line-height: 1.5;
	}

	.pill-row-top {
		display: flex;
		align-items: center;
		font-size: var(--font-size-14);
	}

	.pill-row-bottom {
		display: flex;
		align-items: center;
		gap: var(--space-8);
		font-size: var(--font-size-12);
		font-style: italic;
	}

	:global(.pill-message) {
		font-style: italic;
		pointer-events: auto;
	}

	.pill-author {
		font-weight: normal;
	}

	.pill-sha {
		font-size: var(--font-size-12);
	}

	.run-id-sub-pill {
		position: absolute;
		top: -28px;
		left: 247px;
		/*gap: 4px;*/
		display: flex;
		width: auto;
		height: 20px;
		border-radius: var(--rounded-corner-2) var(--rounded-corner-2) 0 var(--rounded-corner-2);
		padding: var(--space-4);
		background-color: var(--color-black);
		align-items: center;
		pointer-events: none;
	}

	.run-id-sub-pill-label {
		text-transform: uppercase;
		font-size: var(--font-size-10);
		color: var(--color-yellow-saturated);
		font-family: var(--font-heading);
	}

	.run-id-sub-pill-value {
		font-size: var(--font-size-10);
		font-family: var(--font-body);
		color: var(--color-white);
		padding: 0 4px;
		border-radius: 3px;
		color: var(--color-white);
	}

	.div2 {
		grid-column-start: 3;
		position: absolute;
		top: 14px;
		right: 10px;
		width: 50px;
		height: 50px;
	}

	.div3 {
		grid-column: span 3 / span 3;
		grid-row-start: 2;
	}

	.div4 {
		grid-row-start: 3;

		justify-self: self-start;
	}

	.div5 {
		width: auto;
		grid-row-start: 3;
		position: relative;
	}

	.div6 {
		grid-row-start: 3;
		display: flex;
		justify-content: right;
	}

	.div7 {
		grid-column: span 3 / span 3;
	}

	.div8 {
		grid-column: span 3 / span 3;
		width: 100%;
		display: flex;
		justify-content: space-around;
	}

	.node {
		position: relative;
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr);
		grid-template-rows: auto;
		gap: 0px;
		align-items: center;
		padding: var(--space-4);
		border: 1.5px solid var(--color-black);
		box-sizing: border-box;
		pointer-events: all;
		transform-origin: center;
		border-radius: 2px;
		/*box-shadow: var(--box-shadow);*/
		background-color: var(--color-node);
		overflow: visible;
		transition: background-color 260ms ease-in-out;
		isolation: isolate;
	}

	.node::before {
		content: '';
		position: absolute;
		inset: -1.5px;
		border-radius: 2px;
		background: var(--card-spot);
		opacity: 0.2;
		pointer-events: none;
		z-index: -1;
		transform: translate(2px, -2px);
	}

	.run-build-button {
		grid-column: 2;
		grid-row: 4;
	}

	.node-name {
		width: 200px;
		margin: 0;
		margin: var(--space-8);
		pointer-events: auto;
	}

	.outer {
		position: absolute;
		width: auto;
		display: flex;
		justify-content: space-between;
		border: 1.5px solid var(--color-black);
		flex-direction: column;
		padding: var(--space-8);
	}
</style>
