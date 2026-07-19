<script lang="ts">
	import { page } from '$app/state';
	import type {
		GraphNode,
		GraphPageData,
		MouseGraph,
		NewCord,
		PanZoom,
		ProjectSettings
	} from '../app';
	import { cancelBuild, saveNodes, triggerBuild, deleteNodes, createNode } from '$lib/api.svelte';
	import {
		deleteNodeFromGraph,
		getCordsMapContext,
		getNodesMapContext,
		getRunningPipelineState
	} from '$lib/utils.svelte';
	import { SvelteMap, SvelteSet } from 'svelte/reactivity';
	import { onMount, untrack } from 'svelte';
	import Portal from './portal.svelte';
	import { rectToCanvas, screenToCanvas } from '$lib/pan-zoom.svelte';
	import { getHistoryManagerFromContext } from '$lib/history-manager.svelte';
	import { NODE_HEIGHT, NODE_WIDTH } from '$lib/constants';
	import Action from './action.svelte';
	import ActionMotionProvider from './action-motion-provider.svelte';
	import { command } from '$app/server';
	import { ActionContext, ConnectorType, InteractionType } from '$lib/enums';
	import { createCordId } from '$lib/graph-node/helpers';
	import { v7 as uuidv7 } from 'uuid';

	interface Props {
		data: GraphPageData;
		panZoom: PanZoom;
		commandDialogNodeId: string;
		buildDialogNodeId: string;
		hoveredNodeId: string;
		isFocusedOnNodeName: boolean;
		isFocusedOnCommand: boolean;
		mouse: MouseGraph;
		viewportRef: HTMLDivElement;
		cursor: string;
		projectSettings: ProjectSettings;
	}

	let {
		data,
		commandDialogNodeId,
		buildDialogNodeId,
		panZoom,
		hoveredNodeId,
		viewportRef,
		projectSettings,
		cursor = $bindable(),
		mouse = $bindable(),
		isFocusedOnNodeName = $bindable(),
		isFocusedOnCommand = $bindable()
	}: Props = $props();

	const nodesMap = getNodesMapContext()();
	const cordsMap = getCordsMapContext()();
	let historyManager = getHistoryManagerFromContext();
	let actionArc = {
		radius: 145,
		startAngle: -223,
		endAngle: 24,
		rotation: 143
	};

	let graphId = page.params.graphId!;
	let graphName = $derived(data.graph.name);
	let disableCancelBuild = $state(getRunningPipelineState().running);
	// TODO WE NEED A TEST CASE FOR THIS
	let unusableNodesMap = $derived.by(() => {
		const allDeadNodes = nodesMap.entries().every(([_, node]) => node.markedForDeletion);
		return nodesMap.size === 0 || allDeadNodes;
	});
	let showContextMenu = $state(false);
	let disconnector = $state({
		show: false,
		x: 0,
		y: 0
	});
	let coordinates = $state({
		x: 0,
		y: 0
	});

	let nearestNodeId = $state<string>('');
	let connectorType = $state<ConnectorType>();

	$effect(() => {
		if (getRunningPipelineState().running) {
			disableCancelBuild = false;
		} else {
			disableCancelBuild = true;
		}
	});

	$effect(() => {
		// it's possible for an undo redo action to occur whilst the disconnect all action is on screen i.e. no left mouse click is registered to close the action
		// to prevent the action staying on screen when this flow is happening we just clear the action when the number of connected nodes is 0
		if (
			disconnector.show &&
			nearestNodeId &&
			connectorType &&
			nodesMap.get(nearestNodeId)!.connectors[connectorType].connectedNodeIds.size === 0
		) {
			untrack(() => {
				disconnector.show = false;
				nearestNodeId = '';
				connectorType = undefined;
			});
		}
	});

	async function handleCreateNode() {
		const id = uuidv7();

		let x = 0;
		let y = 0;

		if (mouse.coordinates.x === null && mouse.coordinates.y === null) {
			// the mouse was never moved on first load we have to fallback to the middle of the screen,
			// not great, but it's better than defaulting to the top left of the screen
			// this branch is never executed again once the coordinates have been set with a mouse move
			const boundingBox = viewportRef.getBoundingClientRect();
			x = boundingBox.width / 2;
			y = boundingBox.height / 2;
		} else {
			x = mouse.coordinates.x;
			y = mouse.coordinates.y;
		}

		const canvasSpaceCoordinates = screenToCanvas(panZoom, x, y);

		const newNode: GraphNode = {
			id: id,
			markedForDeletion: false,
			command: '',
			coordinates: {
				// node_n / 2 is just to position the center of the node on the mouse pointer
				x: canvasSpaceCoordinates.x - NODE_WIDTH / 2,
				y: canvasSpaceCoordinates.y - NODE_HEIGHT / 2
			},
			name: '',
			gitSettings: projectSettings.gitSettings,
			builds: new SvelteMap(),
			connectors: {
				input: {
					connectedNodeIds: new SvelteSet(),
					id
				},
				output: {
					connectedNodeIds: new SvelteSet(),
					id
				}
			},
			failed: false,
			running: false
		};

		const statefulNode = $state(newNode);
		historyManager.execute({
			call: () => {
				if (nodesMap.get(id)) {
					nodesMap.get(id)!.markedForDeletion = false;
				}
				nodesMap.set(id, statefulNode);
			},
			undo: () => {
				nodesMap.get(id)!.markedForDeletion = true;
			}
		});
	}

	async function handleDisconnectAllNodes() {
		const cordsRef = new Map();
		for (const [key, value] of cordsMap.entries()) {
			cordsRef.set(key, structuredClone(value));
		}
		const deletedRefs = {} as {
			[key: string]: { input: Set<string>; output: Set<string> };
		};

		for (const [key, value] of nodesMap) {
			deletedRefs[key] = {
				input: $state.snapshot(value.connectors.input.connectedNodeIds),
				output: $state.snapshot(value.connectors.output.connectedNodeIds)
			};
		}

		historyManager.execute({
			call: () => {
				for (const [_, value] of nodesMap) {
					value.connectors.input.connectedNodeIds.clear();
					value.connectors.output.connectedNodeIds.clear();
				}
				cordsMap.clear();
				saveNodes(page.params.graphId!, graphName, nodesMap);
			},
			undo: () => {
				for (const [key, value] of cordsRef) {
					cordsMap.set(key, value);
				}
				for (const [key, value] of nodesMap) {
					value.connectors.input.connectedNodeIds = new SvelteSet(deletedRefs[key].input);
					value.connectors.output.connectedNodeIds = new SvelteSet(deletedRefs[key].output);
				}
				saveNodes(page.params.graphId!, graphName, nodesMap);
			}
		});
	}

	function handleDisconnectNodesConnectedToAGivenNode() {
		let type = $state.snapshot(connectorType!);
		let nodeId = $state.snapshot(nearestNodeId!);

		// If my node is an input then everything connected to me is an output
		// and vice versa
		const inverseConnector =
			type === ConnectorType.Input ? ConnectorType.Output : ConnectorType.Input;

		const node = nodesMap.get(nearestNodeId)!;

		const connectedNodeIdRefsToBin = $state.snapshot(node.connectors[type].connectedNodeIds);

		const nodeIdsConnectedToMe = node.connectors[type].connectedNodeIds;

		/**
		 * These ids are just nodes that are connected
		 * We have to delete connections from two places: the output and the input
		 */
		const cordsForTheBin: {
			cordId: string;
			inputNodeId: string;
			outputNodeId: string;
		}[] = [];

		for (const connectedNodeId of nodeIdsConnectedToMe) {
			const connectedNode = nodesMap.get(connectedNodeId);
			if (type === ConnectorType.Output) {
				cordsForTheBin.push({
					cordId: createCordId(nearestNodeId, connectedNode!.id),
					inputNodeId: connectedNode!.id,
					outputNodeId: nodeId
				});
			} else {
				cordsForTheBin.push({
					cordId: createCordId(connectedNode!.id, nodeId),
					inputNodeId: nearestNodeId,
					outputNodeId: connectedNode!.id
				});
			}
		}
		historyManager.execute({
			call: () => {
				cordsForTheBin.forEach(({ cordId, inputNodeId, outputNodeId }) => {
					// bin this cord from the map
					cordsMap.delete(cordId);
					// if I am an output then we want to disconnect all of the input nodes connected to me
					const connectedId = type === ConnectorType.Output ? inputNodeId : outputNodeId;
					// find the connected node
					const connectedNode = nodesMap.get(connectedId);
					// on that node delete its reference to me
					connectedNode!.connectors[inverseConnector].connectedNodeIds.delete(nodeId);
				});

				// now on my own node I can clear myself of connected node ids
				node.connectors[type!].connectedNodeIds.clear();
			},
			undo: () => {
				// on this node, reinstate all of the nodes that were connected to me
				node.connectors[type!].connectedNodeIds = new SvelteSet(connectedNodeIdRefsToBin);
				cordsForTheBin.forEach(({ cordId, inputNodeId, outputNodeId }) => {
					cordsMap.set(cordId, {
						inputNodeId: inputNodeId,
						outputNodeId: outputNodeId,
						animationCount: 0
					} as NewCord);
					// if I am an output then reconnect all of the inputs to me
					const connectedId = type === ConnectorType.Output ? inputNodeId : outputNodeId;
					// on that node mark it as having a connection to me
					nodesMap.get(connectedId)!.connectors[inverseConnector].connectedNodeIds.add(nodeId);
				});
			}
		});
	}

	function handleDeleteNodes() {
		const cordsRef = new Map();
		for (const [key, value] of cordsMap.entries()) {
			cordsRef.set(key, structuredClone(value));
		}

		const nodesMapConnectedNodes = new Map();

		historyManager.execute({
			call: () => {
				/*
					We do not hard delete the nodes, but we do clear the connections.
					This is because a user may bin nodes whilst a pipeline is running.
					If we hard delete the nodes then the pipeline would trigger a SSE
					to a client for a missing node.
				*/
				for (const [_, node] of nodesMap.entries()) {
					node.markedForDeletion = true;
					const input = structuredClone(node.connectors.input.connectedNodeIds);
					const output = structuredClone(node.connectors.output.connectedNodeIds);
					nodesMapConnectedNodes.set(node.id, { input, output });
					node.connectors.input.connectedNodeIds.clear();
					node.connectors.output.connectedNodeIds.clear();
				}
				cordsMap.clear();
				deleteNodes(nodesMap, cordsMap, graphId);
			},
			undo: () => {
				for (const [_, node] of nodesMap.entries()) {
					node.markedForDeletion = false;
					const { input, output } = nodesMapConnectedNodes.get(node.id);
					node.connectors.input.connectedNodeIds = input;
					node.connectors.output.connectedNodeIds = output;
				}
				for (const [key, value] of cordsRef) {
					cordsMap.set(key, value);
				}
				saveNodes(page.params.graphId!, graphName, nodesMap);
			}
		});
	}

	async function onCancelBuild() {
		const state = getRunningPipelineState();
		if (state.pipelineExecutionId === '') {
			throw new Error('No running pipeline execution id. State borked');
		}
		let original = $state.snapshot(cursor);
		cursor = 'wait';
		await cancelBuild(graphId, getRunningPipelineState().pipelineExecutionId);
		cursor = original;
	}

	async function handleTriggerBuild(event: MouseEvent) {
		disableCancelBuild = false;

		let originalCursor = $state.snapshot(cursor);
		cursor = 'wait';

		const response = await triggerBuild({
			tailEndNodeId: null,
			graphId: page.params.graphId,
			// Always defaults to latest
			commitRef: 'HEAD',
			graphName: graphName,
			nodes: nodesMap
		});
		if (response.status === 401) {
			alert(
				'A build cannot be triggerred. You either need to enable the use of local repos or add a github token in the global settings page'
			);
			disableCancelBuild = true;
		} else if (response.status != 202) {
			alert(`${await response.text()}`);
			disableCancelBuild = true;
		}

		cursor = originalCursor;
	}

	function rightMouseClick(event: MouseEvent) {
		const element = event.target as HTMLElement;
		const interactionElement = element.closest('[data-interaction-type]') as HTMLElement | null;
		const interactionType: string | undefined =
			interactionElement?.attributes.getNamedItem('data-interaction-type')?.value;
		if (element.closest('#script-dialog') || element.closest('#git-dialog')) {
			return;
		}

		if (!showContextMenu) {
			event.preventDefault();
		}

		if (event.button === 2) {
			mouse.isHoldingMouseDown = false;
			coordinates.x = event.pageX;
			coordinates.y = event.pageY;
			// TODO, pass all of these interactions in memory this is brittle
			if (interactionType === InteractionType.Connector && interactionElement) {
				nearestNodeId = interactionElement.closest('.node')!.id.slice(5);
				if (!nearestNodeId) {
					throw new Error('OOPS');
				}
				connectorType = interactionElement.attributes.getNamedItem('data-connector-type')
					?.value as ConnectorType;
				if (!connectorType) {
					throw new Error('WHAT');
				}
				const connectedNodeSize =
					nodesMap.get(nearestNodeId)!.connectors[connectorType].connectedNodeIds.size;

				if (connectedNodeSize > 0) {
					const connectorVisual = interactionElement.querySelector(
						'[data-connector-visual="true"]'
					) as HTMLElement | null;
					calculateSecondaryPosition(connectorVisual ?? interactionElement, connectorType);
				}
			} else {
				showContextMenu = !showContextMenu;
			}
		}
	}

	function leftMouseClick() {
		showContextMenu = false;
		disconnector.show = false;
		nearestNodeId = '';
		connectorType = undefined;
	}

	function handleKeyPress(event: KeyboardEvent) {
		if (event.repeat) {
			return;
		}

		// if (!!hoveredNodeId) {
		// 	return;
		// }
		if (
			event.key.toLowerCase() === 'd' &&
			hoveredNodeId.length > 0 &&
			commandDialogNodeId === '' &&
			buildDialogNodeId === '' &&
			!isFocusedOnNodeName &&
			!isFocusedOnCommand
		) {
			deleteNodeFromGraph($state.snapshot(hoveredNodeId), nodesMap, cordsMap, historyManager);
			hoveredNodeId = '';
			isFocusedOnNodeName = false;
		}
		if (
			event.key.toLowerCase() === 'n' &&
			commandDialogNodeId === '' &&
			buildDialogNodeId === '' &&
			!isFocusedOnNodeName
		) {
			handleCreateNode();
		}
	}

	function calculateActionPos(
		index: number,
		total: number,
		centreX: number,
		centreY: number,
		radius: number,
		startAngle: number,
		endAngle: number,
		rotation: number
	) {
		const progress = total <= 1 ? 0.5 : index / (total - 1);
		const angle = startAngle + (endAngle - startAngle) * progress + rotation;
		const radians = (angle * Math.PI) / 180;
		return {
			x: centreX + radius * Math.cos(radians),
			y: centreY + radius * Math.sin(radians)
		};
	}

	const ACTION_DISPLAY_DELAY_MS = 140;

	function calculateActionDisplayDelay(index: number, total: number) {
		if (total < 1) {
			return 0;
		}

		const progress = index / (total - 1);
		return Math.round(ACTION_DISPLAY_DELAY_MS * Math.sin((progress * Math.PI) / 2));
	}

	function getPrimaryActionCentre() {
		return coordinates;
	}

	let primaryActionMenu = $derived([
		{
			variant: 'button',
			context: ActionContext.Canvas,
			text: 'Disconnect Nodes',
			disabled: cordsMap.size === 0,
			backgroundColour: '--color-action-1',
			onClick: () => handleDisconnectAllNodes()
		},
		{
			variant: 'button',
			text: 'Cancel Build',
			context: ActionContext.Canvas,
			disabled: disableCancelBuild,
			backgroundColour: '--color-purple',
			onClick: () => onCancelBuild()
		},
		{
			variant: 'button',
			text: 'Delete Nodes',
			disabled: unusableNodesMap,
			context: ActionContext.Canvas,
			backgroundColour: '--color-action-3',
			onClick: () => handleDeleteNodes()
		},
		{
			variant: 'link',
			text: 'Graph Settings',
			context: ActionContext.Canvas,
			href: `/settings/project/${page.params.graphId}`,
			backgroundColour: '--color-action-4',
			onClick: () => {}
		},
		{
			variant: 'link',
			text: 'Global Settings',
			context: ActionContext.Canvas,
			href: '/settings/global',
			backgroundColour: '--color-action-5',
			onClick: () => {}
		},
		{
			variant: 'button',
			text: 'Create Node',
			context: ActionContext.Canvas,
			backgroundColour: '--color-action-6',
			onClick: () => handleCreateNode()
		},
		{
			variant: 'button',
			text: 'Trigger Build',
			context: 'canvas',
			disabled: unusableNodesMap,
			backgroundColour: '--color-action-7',
			onClick: (event: MouseEvent) => handleTriggerBuild(event)
		}
	]);

	let secondaryActionMenu = $derived({
		variant: 'button',
		context: ActionContext.Connector,
		text: 'Detach Nodes',
		backgroundColour: '--color-action-5',
		onClick: () => handleDisconnectNodesConnectedToAGivenNode()
	});

	function calculateSecondaryPosition(connectorRef: HTMLElement, connectorType: ConnectorType) {
		const rect = connectorRef!.getBoundingClientRect();
		const canvasSpace = rectToCanvas(panZoom, rect);
		const middleX = canvasSpace.x + canvasSpace.width / 2;
		const middleY = canvasSpace.y + canvasSpace.height / 2;
		const offset = connectorType === ConnectorType.Input ? -80 : 80;
		disconnector = {
			show: true,
			x: middleX + offset,
			y: middleY
		};
	}

	onMount(() => {
		document.addEventListener('click', leftMouseClick, { passive: true });
		document.addEventListener('keydown', handleKeyPress, { passive: true });
		document.addEventListener('contextmenu', rightMouseClick);
		return () => {
			document.removeEventListener('keydown', handleKeyPress);
			document.removeEventListener('click', leftMouseClick);
			document.removeEventListener('contextmenu', rightMouseClick);
		};
	});
</script>

<ActionMotionProvider>
	<Portal zIndex={1}>
		{#if showContextMenu}
			{@const actionCentre = getPrimaryActionCentre()}
			{#each primaryActionMenu as action, i}
				{@const pos = calculateActionPos(
					i,
					primaryActionMenu.length,
					actionCentre.x,
					actionCentre.y,
					actionArc.radius,
					actionArc.startAngle,
					actionArc.endAngle,
					actionArc.rotation
				)}
				<Action
					backgroundColour={action.backgroundColour}
					variant={action.variant}
					disabled={action.disabled || false}
					onClick={action.onClick}
					href={action.href}
					context={action.context}
					coordinates={{
						x: pos.x,
						y: pos.y
					}}
					motionOffset={{
						x: actionCentre.x - pos.x,
						y: actionCentre.y - pos.y
					}}
					displayDelay={calculateActionDisplayDelay(i, primaryActionMenu.length)}
				>
					{action.text}
				</Action>
			{/each}
		{/if}
	</Portal>
	<Portal zIndex={2} root="canvas">
		{#if disconnector.show}
			<Action
				disabled={false}
				displayDelay={0}
				href={''}
				backgroundColour={secondaryActionMenu.backgroundColour}
				variant={secondaryActionMenu.variant}
				onClick={secondaryActionMenu.onClick}
				context={secondaryActionMenu.context}
				coordinates={{
					x: disconnector.x,
					y: disconnector.y
				}}
				motionOffset={{
					x: 0,
					y: 0
				}}
			>
				{secondaryActionMenu.text}
			</Action>
		{/if}
	</Portal>
</ActionMotionProvider>

<style>
</style>
