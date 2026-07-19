<script lang="ts">
	import NodeComponent from '$lib/components/node.svelte';
	import {
		type Cord,
		type GraphPageData,
		type NodesMap,
		type DraggedCord,
		type PanZoom,
		type Vector2D,
		type MouseGraph,
		type GraphNode
	} from '$lib/app';
	import { onMount, untrack } from 'svelte';
	import { currentSelectedNodeStore, globalState } from '$lib/store';
	import GraphManager from '$lib/components/graph-manager.svelte';
	import Portal from '$lib/components/portal.svelte';
	import CordComponent from '$lib/components/cord.svelte';
	import DraggedCordComponent from '$lib/components/dragged-cord.svelte';
	import { ConnectorType, EventType, InteractionType } from '$lib/enums';
	import { isCyclicDependency } from '$lib';
	import {
		createCordId,
		getInputConnectorElementId,
		getOutputConnectorElementId
	} from '$lib/graph-node/helpers';
	import {
		backendFailures,
		getCordsMapContext,
		getNodesMapContext,
		getRunningPipelineState
	} from '$lib/utils.svelte';
	import {
		isAnyNodeVisible,
		lerpedInertia,
		panToContent,
		rectToCanvas,
		snapToDevicePixels,
		screenToCanvas
	} from '$lib/pan-zoom.svelte';
	import { calculateNewZoomAndPanCoordinates } from '$lib/pan-zoom.svelte';
	import { getHistoryManagerFromContext } from '$lib/history-manager.svelte';
	import { goto } from '$app/navigation';
	import { navigating, page } from '$app/state';
	import CommandDialog from '$lib/components/command-dialog.svelte';
	import WarningDialog from '$lib/components/warning-dialog.svelte';
	import GitDialog from '$lib/components/git-dialog.svelte';
	import Shortcuts from '$lib/components/shortcuts.svelte';
	import ViewportBackground from '$lib/components/viewport-background.svelte';
	import Burst from '$lib/components/burst.svelte';
	import type { Mouse } from '@playwright/test';
	import Button from '$lib/components/button.svelte';
	import Link from '$lib/components/link.svelte';
	import RightClickIcon from '$lib/icons/right-click-icon.svelte';
	import NKeyIcon from '$lib/icons/n-key-icon.svelte';
	import CurvedArrowIcon from '$lib/icons/curved-arrow-icon.svelte';
	import type { SvelteSet } from 'svelte/reactivity';
	import Node from '$lib/components/node.svelte';

	interface Props {
		data: GraphPageData;
	}

	let { data }: Props = $props();

	const initX = page.url.searchParams.get('x');
	const initY = page.url.searchParams.get('y');
	const initZoom = page.url.searchParams.get('zoom');

	let panZoom = $state<PanZoom>({
		screenSpaceDisplacementVector: { x: initX ? Number(initX) : 0, y: initY ? Number(initY) : 0 },
		displacementVector: { x: initX ? Number(initX) : 0, y: initY ? Number(initY) : 0 },
		motionVector: { x: 0, y: 0 },
		zoom: initZoom ? Number(initZoom) : 1,
		targetZoom: initZoom ? Number(initZoom) : 1,
		zoomAnchor: {
			x: 0,
			y: 0
		},
		zoomAnimating: false,
		wheelZoomAccumulator: 0
	});
	let nodesVisible = $state(true);

	let nodesMap = getNodesMapContext()();

	let draggedCord = $state<DraggedCord | null>(null);

	let cordsMap = getCordsMapContext()();

	let historyManager = getHistoryManagerFromContext();

	let commandDialogNodeIdFromUrl = $derived(page.url.searchParams.get('nodeCommandDialogId') ?? '');
	let buildDialogNodeIdFromUrl = $derived(page.url.searchParams.get('nodeBuildDialogId') ?? '');
	let validNodeId = $derived(nodesMap.has(commandDialogNodeIdFromUrl || buildDialogNodeIdFromUrl));
	let commandDialogNodeId = $derived(validNodeId ? commandDialogNodeIdFromUrl : '');
	let buildDialogNodeId = $derived(validNodeId ? buildDialogNodeIdFromUrl : '');

	let isFocusedOnNodeName = $state(false);

	let isFocusedOnCommand = $state(false);

	let viewportRef: HTMLDivElement;

	let lastMovement = $state<Vector2D>({ x: 0, y: 0 });

	let pendingMove: { nodeId: string; fromX: number; fromY: number } | null = null;

	let isPanning = $state(false);

	let mouse = $state<MouseGraph>({
		coordinates: { x: null, y: null },
		isHoldingMouseDown: false
	});

	let hoveredNodeId = $state('');
	let lineDeleteBursts = $state<{ x: number; y: number }[]>([]);

	let hasAckedSyncFailure = $state(false);

	let cursor = $state('grab');

	let isHoldingNode = $state(false);

	function handleLineDeleteBurst(event: MouseEvent) {
		const canvasPoint = screenToCanvas(panZoom, event.clientX, event.clientY);
		lineDeleteBursts = [
			...lineDeleteBursts,
			{
				x: canvasPoint.x,
				y: canvasPoint.y
			}
		];
	}

	function removeLineDeleteBurst(burstToRemove: { x: number; y: number }) {
		lineDeleteBursts = lineDeleteBursts.filter((burst) => burst !== burstToRemove);
	}

	function handleWheel(event: WheelEvent) {
		if (buildDialogNodeId.length > 0) {
			return;
		} else {
			event.preventDefault();
			calculateNewZoomAndPanCoordinates(panZoom, event);
		}
	}

	function buildCommandDialogUrl(nodeId: string | null) {
		if (nodeId) {
			page.url.searchParams.set('nodeCommandDialogId', nodeId);
		} else {
			page.url.searchParams.delete('nodeCommandDialogId');
		}

		return page.url;
	}

	function buildBuildDialogUrl(nodeId: string | null) {
		const url = new URL(page.url);

		if (nodeId) {
			url.searchParams.set('nodeBuildDialogId', nodeId);
		} else {
			url.searchParams.delete('nodeBuildDialogId');
		}

		return url;
	}

	function openCommandDialog(nodeId: string) {
		if (commandDialogNodeId === nodeId) {
			return;
		}

		const url = buildCommandDialogUrl(nodeId);
		goto(url, {
			replaceState: false
		});
	}

	function closeCommandDialog() {
		if (!commandDialogNodeId) {
			return;
		}

		const url = buildCommandDialogUrl(null);

		goto(url, {
			replaceState: true
		});
	}

	function openBuildDialog(nodeId: string) {
		if (buildDialogNodeId === nodeId) {
			return;
		}

		const url = buildBuildDialogUrl(nodeId);
		goto(url, {
			replaceState: false,
			state: {
				...page.state,
				openedBuildDialog: true
			}
		});
	}

	function closeBuildDialog() {
		if (!buildDialogNodeId) {
			return;
		}

		const url = buildBuildDialogUrl(null);

		goto(url, {
			replaceState: false
		});
	}

	function handleMouseDown(event: MouseEvent) {
		if (commandDialogNodeId || buildDialogNodeId || event.button !== 0) {
			return;
		}

		const element = event.target as HTMLElement;
		const interactionType: string | undefined =
			element.attributes.getNamedItem('data-interaction-type')?.value;

		if (event.button === 0 && ['viewport', 'canvas'].includes(element.id)) {
			isPanning = true;
			cursor = 'grabbing';
			return;
		}

		if (interactionType) {
			const interactionTypeAsEnum = interactionType as InteractionType;
			switch (interactionTypeAsEnum) {
				case InteractionType.Connector:
					cursor = 'default';
					const connectorTypeValue: string | undefined =
						element.attributes.getNamedItem('data-connector-type')?.value;
					const connectorTypeAsEnum = connectorTypeValue as ConnectorType;

					if (connectorTypeAsEnum == ConnectorType.Output) {
						const inputConnectorId = element.attributes.getNamedItem('data-connector-id')?.value;
						if (inputConnectorId === undefined) {
							throw new Error('Missing data connector id!');
						}
						const rect = rectToCanvas(panZoom, element.getBoundingClientRect());
						const nodeId: string | undefined =
							element.attributes.getNamedItem('data-node-id')?.value;
						if (!nodeId) {
							throw new Error(`No node id could be tracked for dragged cord ${element.id}`);
						}

						const width = rect.width;
						const height = rect.height;
						const offsetX = width / 2;
						const offsetY = height / 2;

						const canvasMouse = screenToCanvas(panZoom, event.pageX, event.pageY);
						draggedCord = {
							coordinates: {
								x1: rect.x + offsetX,
								y1: rect.y + offsetY,
								x2: canvasMouse.x,
								y2: canvasMouse.y
							},
							originNodeId: nodeId
						};
					}
					break;
				case InteractionType.Node:
					currentSelectedNodeStore.set(element);
					isHoldingNode = true;

					if (event.button === 0) {
						cursor = 'grabbing';
					}

					const nodeId = element.attributes.getNamedItem('data-node-id')?.value;

					if (!nodeId) {
						throw new Error('Could not find node id associated with interaction');
					}

					const node = nodesMap.get(nodeId);

					if (node) {
						const boundingRect: DOMRect = element.getBoundingClientRect();
						const canvasRect = rectToCanvas(panZoom, boundingRect);

						node.coordinates.x = canvasRect.x;
						node.coordinates.y = canvasRect.y;

						pendingMove = {
							nodeId,
							fromX: node.coordinates.x,
							fromY: node.coordinates.y
						};
					}

					break;
			}
		}
	}

	let lerper = lerpedInertia();

	function handleMouseUp(event: MouseEvent) {
		if (event.button === 0) {
			cursor = 'grab';
		}

		if (commandDialogNodeId || buildDialogNodeId) {
			return;
		}

		if (isPanning) {
			isPanning = false;
			nodesVisible = isAnyNodeVisible(panZoom, nodesMap);

			page.url.searchParams.set('x', panZoom.displacementVector.x.toString());
			page.url.searchParams.set('y', panZoom.displacementVector.y.toString());
			goto(page.url, {
				replaceState: true
			});
			lastMovement.x = 0;
			lastMovement.y = 0;
		}

		const target = event.target as HTMLElement;

		mouse.isHoldingMouseDown = false;

		if (pendingMove !== null) {
			const move = pendingMove;
			pendingMove = null;
			const node = nodesMap.get(move.nodeId)!;

			const toX = node.coordinates.x;
			const toY = node.coordinates.y;

			if (toX !== move.fromX || toY !== move.fromY) {
				historyManager.record({
					call: () => {
						const n = nodesMap.get(move.nodeId)!;
						n.coordinates.x = toX;
						n.coordinates.y = toY;
					},
					undo: () => {
						const n = nodesMap.get(move.nodeId)!;
						n.coordinates.x = move.fromX;
						n.coordinates.y = move.fromY;
					}
				});
			}
		}

		if (draggedCord) {
			const targetNodeId: string | undefined =
				target.attributes.getNamedItem('data-node-id')?.value;

			const targetConnectorTypeValue: string | undefined =
				target.attributes.getNamedItem('data-connector-type')?.value;

			const targetConnectorTypeAsEnum = targetConnectorTypeValue as ConnectorType;

			if (targetNodeId && targetConnectorTypeAsEnum == ConnectorType.Input) {
				if (
					!isCyclicDependency({
						source: draggedCord.originNodeId,
						target: targetNodeId,
						nodes: nodesMap
					})
				) {
					const sourceNode = nodesMap.get(draggedCord.originNodeId);
					const targetNode = nodesMap.get(targetNodeId);

					const cordId = createCordId(draggedCord.originNodeId, targetNodeId);

					const outputNodeId = draggedCord.originNodeId;

					historyManager.execute({
						call: () => {
							sourceNode!.connectors.output.connectedNodeIds.add(targetNodeId);
							targetNode!.connectors.input.connectedNodeIds.add(outputNodeId);
							cordsMap.set(cordId, {
								inputNodeId: targetNodeId,
								outputNodeId: outputNodeId,
								animationCount: 0
							});
						},
						undo: () => {
							cordsMap.delete(cordId);
							sourceNode!.connectors.output.connectedNodeIds.delete(targetNodeId);
							targetNode!.connectors.input.connectedNodeIds.delete(outputNodeId);
						}
					});
				}
			}
			draggedCord = null;
		}

		if ($currentSelectedNodeStore != null) {
			currentSelectedNodeStore.set(null);
		}
	}

	function handleMouseMove(event: MouseEvent) {
		if (commandDialogNodeId || buildDialogNodeId) {
			return;
		}
		if (isPanning) {
			panZoom.screenSpaceDisplacementVector.x += event.movementX;
			panZoom.screenSpaceDisplacementVector.y += event.movementY;
			panZoom.displacementVector.x += event.movementX;
			panZoom.displacementVector.y += event.movementY;
			lastMovement.x = event.movementX;
			lastMovement.y = event.movementY;
			return;
		}

		const canvasMouse = screenToCanvas(panZoom, event.pageX, event.pageY);

		const currentZoom = panZoom.zoom;
		const scaledMotionX = event.movementX / currentZoom;
		const scaledMotionY = event.movementY / currentZoom;

		mouse.coordinates.x = event.pageX;
		mouse.coordinates.y = event.pageY;

		if ($globalState.currentSelectedNode) {
			const nodeId =
				$globalState.currentSelectedNode!.attributes.getNamedItem('data-node-id')?.value;
			if (!nodeId) {
				throw new Error('Error: The selected node does not have a valid node ID attribute');
			}
			const node = nodesMap.get(nodeId);
			node!.coordinates.x = node!.coordinates.x + scaledMotionX;
			node!.coordinates.y = node!.coordinates.y + scaledMotionY;
		} else if (draggedCord) {
			draggedCord.coordinates.x2 = canvasMouse.x;
			draggedCord.coordinates.y2 = canvasMouse.y;
		}
	}

	function trackUndoRedo(event: KeyboardEvent) {
		const target = document.activeElement;
		const isEditable =
			target instanceof HTMLTextAreaElement ||
			target instanceof HTMLInputElement ||
			(target instanceof HTMLElement && target.isContentEditable);

		if (isEditable) {
			return;
		}

		const isMac = navigator.platform.toLowerCase().includes('mac');
		const usesPrimaryModifier = isMac ? event.metaKey : event.ctrlKey;

		if (event.key.toLowerCase() === 'z' && event.shiftKey && usesPrimaryModifier) {
			event.preventDefault();
			historyManager.redo();
		} else if (event.key.toLowerCase() === 'z' && usesPrimaryModifier) {
			event.preventDefault();
			historyManager.undo();
		}
	}

	let initialCommand: string = '';
	let activeNodeId: string = '';

	$effect(() => {
		panZoom.zoom;
		untrack(() => {
			if (!navigating.to?.url) {
				page.url.searchParams.set('zoom', panZoom.zoom.toString());
				goto(page.url, { replaceState: true });
			}
		});
	});

	$effect(() => {
		nodesMap.size;
		nodesVisible = isAnyNodeVisible(panZoom, nodesMap);
	});

	$effect(() => {
		if (commandDialogNodeId && activeNodeId !== commandDialogNodeId) {
			activeNodeId = commandDialogNodeId;
			initialCommand = untrack(() => nodesMap.get(commandDialogNodeId)!.command!);
			return;
		}

		if (!commandDialogNodeId && activeNodeId !== '') {
			const trackedNodeId = activeNodeId;
			const previousCommand = initialCommand;
			const trackedNode = untrack(() => nodesMap.get(trackedNodeId));

			activeNodeId = '';
			initialCommand = '';

			if (!trackedNode) {
				return;
			}

			const currentCommand = trackedNode.command;

			if (previousCommand !== currentCommand) {
				historyManager.execute({
					call: () => {
						nodesMap.get(trackedNodeId)!.command = currentCommand;
					},
					undo: () => {
						nodesMap.get(trackedNodeId)!.command = previousCommand;
					}
				});
			}
		}
	});

	let everyNodeMarkedForDeletion = $derived.by(() => {
		for (const [_, value] of nodesMap.entries()) {
			if (!value.markedForDeletion) {
				return false;
			}
		}
		return true;
	});
	onMount(() => {
		viewportRef.addEventListener('mousedown', handleMouseDown);
		document.addEventListener('mouseup', handleMouseUp);
		document.addEventListener('mousemove', handleMouseMove);
		document.addEventListener('keydown', trackUndoRedo);

		const timerId = setTimeout(() => {
			viewportRef.addEventListener('wheel', handleWheel, { passive: false });
		}, 250);

		nodesVisible = isAnyNodeVisible(panZoom, nodesMap);

		if (!nodesVisible) {
			panToContent(panZoom, nodesMap);
			nodesVisible = true;
		}
		return () => {
			getRunningPipelineState().running = false;
			getRunningPipelineState().pipelineExecutionId = '';
			clearInterval(timerId);
			viewportRef.removeEventListener('mousedown', handleMouseDown);
			document.removeEventListener('mouseup', handleMouseUp);
			document.removeEventListener('mousemove', handleMouseMove);
			document.removeEventListener('keydown', trackUndoRedo);
			viewportRef.removeEventListener('wheel', handleWheel);
		};
	});
</script>

<div
	bind:this={viewportRef}
	id="viewport"
	class={isPanning || isHoldingNode || !!draggedCord ? 'no-highlight' : ''}
	style:cursor
	role="region"
>
	<div class="home-link no-highlight">
		<Link href="/">Back to Homepage</Link>
	</div>

	{#if !nodesVisible && !everyNodeMarkedForDeletion}
		<div class="pan-back-button">
			<Button
				style="border-radius: var(--rounded-corner-8);"
				variant="primary"
				width="180px"
				height="40px"
				onclick={() => {
					panToContent(panZoom, nodesMap);
					nodesVisible = true;
				}}
			>
				Back to Content
			</Button>
		</div>
	{/if}

	<ViewportBackground {panZoom} />
	{#if false}
	{/if}
	{#if nodesMap.size === 0 || everyNodeMarkedForDeletion}
		<div class="graph-name-overlay">
			<div class="wrapper">
				<h1>
					<span style="position: relative; top: 5px; left: 5px;">
						<RightClickIcon />
					</span>
					or <span style="position: relative; top: 13px; left: 0px;"><NKeyIcon /> </span> to create a
					node
				</h1>
			</div>
		</div>
	{/if}
	<div
		id="canvas"
		style:transform={`translate3d(${snapToDevicePixels(panZoom.displacementVector.x)}px, ${snapToDevicePixels(panZoom.displacementVector.y)}px, 0) scale(${panZoom.zoom})`}
		style:transform-origin="0 0"
		style="z-index: 0;"
	>
		{#each lineDeleteBursts as burst, index (index)}
			<div class="line-delete-burst-anchor" style={`left: ${burst.x}px; top: ${burst.y}px;`}>
				<Burst
					count={24}
					distanceMin={44}
					distanceMax={120}
					durationMs={600}
					easing="ease-out"
					sizeMin={9}
					sizeMax={30}
					onComplete={() => removeLineDeleteBurst(burst)}
				/>
			</div>
		{/each}
		<GraphManager
			{panZoom}
			{data}
			projectSettings={data.projectSettings}
			{commandDialogNodeId}
			{buildDialogNodeId}
			{viewportRef}
			{hoveredNodeId}
			bind:cursor
			bind:mouse
			bind:isFocusedOnNodeName
			bind:isFocusedOnCommand
		/>
		{#each nodesMap.entries() as [nodeId, node] (nodeId)}
			{#if !node.markedForDeletion}
				<NodeComponent
					{nodeId}
					{panZoom}
					{commandDialogNodeId}
					{buildDialogNodeId}
					onOpenCommandDialog={openCommandDialog}
					onCloseCommandDialog={closeCommandDialog}
					onCloseBuildDialog={closeBuildDialog}
					onOpenBuildDialog={openBuildDialog}
					bind:isFocusedOnNodeName
					bind:isFocusedOnCommand
					bind:hoveredNodeId
				/>
			{/if}
		{/each}

		<svg
			id="svg-portal"
			shape-rendering="crispEdges"
			width="100%"
			height="100%"
			xmlns="http://www.w3.org/2000/svg"
			style="z-index: 1;"
		>
			{#if draggedCord}
				<DraggedCordComponent coordinates={draggedCord.coordinates} />
			{/if}

			{#each cordsMap.entries() as [cordId, cord] (cordId)}
				<CordComponent {cordId} cordData={cord} onDeleteBurst={handleLineDeleteBurst} />
			{/each}
		</svg>
	</div>

	{#if buildDialogNodeId && !nodesMap.get(buildDialogNodeId)?.markedForDeletion}
		<GitDialog nodeId={buildDialogNodeId} onRequestClose={closeBuildDialog} bind:cursor />
	{/if}

	{#if commandDialogNodeId && !nodesMap.get(commandDialogNodeId)?.markedForDeletion}
		<CommandDialog nodeId={commandDialogNodeId} onRequestClose={closeCommandDialog} />
	{/if}

	{#if backendFailures().count >= 3 && backendFailures().eventType !== EventType.PipelineSyncFailed}
		<WarningDialog onRequestClose={() => (backendFailures().count = 0)}>
			The backend has failed to respond multiple times. Any recent changes you may have made will
			not have been persisted! Check the network tab for more info. Try refreshing your browser
			afterwards.
		</WarningDialog>
	{/if}

	{#if backendFailures().count > 0 && backendFailures().eventType === EventType.PipelineSyncFailed && !hasAckedSyncFailure}
		<WarningDialog
			onRequestClose={() => {
				backendFailures().count = 0;
				hasAckedSyncFailure = true;
			}}
		>
			The backend has failed to perform a synchronise on the build pipeline. This means that each
			time someone commits to a repo used within this project, we are are not automatically running
			a new build. <br /><br />Error Message:
			{backendFailures().errorMessage}
			<br /><br />
			For more info check the backend server logs.
		</WarningDialog>
	{/if}

	<Shortcuts graphName={data.projectSettings.name} />
</div>

<style>
	.graph-name-overlay {
		position: fixed;
		top: 50%;
		width: 100%;
		height: 100%;
		margin: 0 auto;
		z-index: 1000;
		pointer-events: none;
		text-align: center;
		background: transparent;
		z-index: 0;
	}

	h1 {
		font-family: var(--font-handwrite);
		width: 100%;
		height: 100%;
	}

	#global-settings-overlay {
		position: fixed;
		top: 20px;
		left: 20px;
		z-index: 1000;
	}

	#svg-portal {
		pointer-events: none;
		position: absolute;
		top: 0;
		left: 0;
		overflow: visible;
	}

	#viewport {
		width: 100%;
		height: 100%;
		position: absolute;
		top: 0;
		left: 0;
		overflow: hidden;
		touch-action: none;
		overscroll-behavior: none;
	}

	#canvas {
		width: 100%;
		height: 100%;
		position: relative;
		transform-origin: 0 0;
		touch-action: none;
	}
	.line-delete-burst-anchor {
		position: absolute;
		width: 0;
		height: 0;
	}

	.pan-back-button {
		position: fixed;
		top: 90%;
		left: 50%;
		transform: translate(-50%, -50%);
		z-index: 1000;
	}

	.home-link {
		position: fixed;
		top: 20px;
		right: 20px;
		z-index: 1000;
		pointer-events: auto;
	}
	.wrapper {
		position: relative;
		width: 100%;
		height: 100%;
	}
</style>