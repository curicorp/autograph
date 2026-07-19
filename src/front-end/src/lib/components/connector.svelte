<script lang="ts">
	import { ConnectorType } from '../enums';
	import { getConnectorId } from '$lib';
	import { createCordId } from '$lib/graph-node/helpers';
	import {
		getCordsMapContext,
		getNodeFromNodeMapContext,
		getNodesMapContext
	} from '$lib/utils.svelte';
	import { getHistoryManagerFromContext } from '$lib/history-manager.svelte';
	import { SvelteSet } from 'svelte/reactivity';
	import { canvasToScreen, rectToCanvas, screenToCanvas } from '$lib/pan-zoom.svelte';
	import type { BuildState, NewCord, PanZoom } from '$lib/app';
	import Portal from './portal.svelte';
	import Button from './button.svelte';
	import Burst from './burst.svelte';
	import { onMount } from 'svelte';

	interface Props {
		nodeId: string;
		type: ConnectorType;
		ref?: HTMLDivElement;
		panZoom: PanZoom;
		buildState: BuildState;
	}

	let { panZoom, nodeId, type, ref = $bindable() }: Props = $props();

	let nodesMap = getNodesMapContext()();
	let disconnector = $state({
		show: false,
		x: 0,
		y: 0
	});

	let node = $derived(nodesMap.get(nodeId)!);

	let nodeIdsConnectedToMe = $derived(node.connectors[type].connectedNodeIds);

	let previousSize = node.connectors[type].connectedNodeIds.size;
	let renderConnection = $state(false);

	$effect(() => {
		/*
			TODO: There is a "bug" here. If I delete a node,
			THEN undo, the particle anim appears, but not on the deleted node that has a connection reimplemnented.
			Can we fix this by tracking the undo/redo state as well?
		*/
		if (type === ConnectorType.Output) {
			return;
		}
		const size = node.connectors[type].connectedNodeIds.size;

		if (size === 0 || size < previousSize) {
			renderConnection = false;
		}

		if (size > previousSize) {
			renderConnection = true;
		}

		previousSize = size;
	});

	let connectorRef: HTMLDivElement;
	let buttonRef: HTMLButtonElement;
	let cordsMap = getCordsMapContext()();

	const getConnectorIdValue = $derived(getConnectorId(type, nodeId));

	const historyManager = getHistoryManagerFromContext();

	function onMouseUp() {
		nodeIdsConnectedToMe = node.connectors[type].connectedNodeIds;
		if (nodeIdsConnectedToMe.size === 0) return;
	}
</script>

<div
	bind:this={ref}
	id={getConnectorIdValue}
	data-node-id={nodeId}
	data-connector-id={getConnectorIdValue}
	data-interaction-type="connector"
	data-connector-type={type.toString()}
	onmouseup={onMouseUp}
	role="button"
	tabindex="0"
	class="no-hightlight wrapper"
	class:input-wrapper={type === ConnectorType.Input}
	class:output-wrapper={type === ConnectorType.Output}
>
	<div
		bind:this={connectorRef}
		data-connector-visual="true"
		class="connector"
		class:input-connector={type === ConnectorType.Input}
		class:output-connector={type === ConnectorType.Output}
	>
		<!-- {#if renderConnection}
			<Burst
				count={24}
				distanceMin={44}
				distanceMax={120}
				durationMs={600}
				easing="ease-out"
				sizeMin={9}
				sizeMax={30}
			/>
		{/if} -->
		<div class="connector-visual">
			<div class="ring ring--outer"></div>
			<div class="ring ring--inner"></div>
			{#if renderConnection}
				<div
					onanimationend={() => {
						setTimeout(() => {
							renderConnection = false;
						}, 100);
					}}
					class="connector-ring-anim"
				></div>
			{/if}
		</div>
	</div>
</div>

<style>
	.wrapper {
		display: flex;
		align-items: center;
		cursor: default;
		overflow: visible;
		width: 20px;
		height: 20px;
	}

	.input-wrapper {
		justify-content: flex-end;
	}

	.output-wrapper {
		justify-content: flex-start;
	}

	.connector {
		position: relative;
		pointer-events: none;
		width: 20px;
		height: 20px;
		margin: auto;
		border-radius: 50%;
	}

	.connector-visual {
		position: relative;
		width: 100%;
		height: 100%;
		transition: transform 0.08s ease-in-out;
	}

	.wrapper:hover .connector-visual {
		transform: scale(1.3);
	}

	.ring {
		position: absolute;
		top: 50%;
		left: 50%;
		border-radius: 50%;
		transform: translate(-50%, -50%);
		box-sizing: border-box;
	}

	.ring--outer {
		width: 20px;
		height: 20px;
		border: 2px solid var(--color-black);
	}

	.ring--inner {
		width: 10px;
		height: 10px;
		background: var(--color-white);
		border: 1px solid var(--color-black);
		transition: background 0.08s ease-in-out;
	}

	.wrapper:hover .ring--inner {
		background: var(--color-uplifted-teal);
	}

	.connector-ring-anim {
		--connector-ring-start: 0%;
		--connector-ring-end: 0%;
		--connector-ring-color: var(--color-action-2);
		position: absolute;
		top: 50%;
		left: 50%;
		z-index: 0;
		width: 20px;
		height: 20px;
		border-radius: 50%;
		transform: translate(-50%, -50%) rotate(0deg);
		background: conic-gradient(
			from 0deg,
			transparent 0 var(--connector-ring-start),
			var(--connector-ring-color) var(--connector-ring-start) var(--connector-ring-end),
			transparent var(--connector-ring-end) 100%
		);
		/*animation: connector-ring-fill 800ms linear forwards;*/
	}

	@property --connector-ring-start {
		syntax: '<percentage>';
		inherits: false;
		initial-value: 0%;
	}

	@property --connector-ring-end {
		syntax: '<percentage>';
		inherits: false;
		initial-value: 0%;
	}

	@keyframes connector-ring-fill {
		0% {
			--connector-ring-start: 0%;
			--connector-ring-end: 0%;
		}

		45% {
			--connector-ring-start: 0%;
			--connector-ring-end: 100%;
		}

		to {
			--connector-ring-start: 100%;
			--connector-ring-end: 100%;
		}
	}
</style>
