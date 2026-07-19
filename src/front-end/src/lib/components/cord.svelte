<script lang="ts">
	import type { CordCoordinates, NewCord } from '../app';
	import Line from './line.svelte';
	import { getCordsMapContext, getNodesMapContext } from '$lib/utils.svelte';
	import { createCordId } from '$lib/graph-node/helpers';
	import { getHistoryManagerFromContext } from '$lib/history-manager.svelte';

	// TODO: Calculate with get boundingclientrect on mount
	// Input connector: left side, vertically centered in 300x300 node
	const INPUT_CONNECTOR_OFFSET = { x: 15, y: 109 };
	// Output connector: right side, vertically centered
	const OUTPUT_CONNECTOR_OFFSET = { x: 415, y: 109 };

	interface Props {
		cordId: string;
		cordData: NewCord;
		onDeleteBurst?: (event: MouseEvent) => void;
	}

	let { cordData, cordId, onDeleteBurst }: Props = $props();

	let nodesMap = getNodesMapContext()();
	let cordsMap = getCordsMapContext()();

	let historyManager = getHistoryManagerFromContext();
	function onClickRemove() {
		const inputNodeId = cordData.inputNodeId;
		const outputNodeId = cordData.outputNodeId;
		const cordId = createCordId(outputNodeId, inputNodeId);
		const binnedCord = structuredClone(cordsMap.get(cordId)!);

		historyManager.execute({
			call: () => {
				cordsMap.delete(cordId);
				nodesMap.get(inputNodeId)!.connectors.input.connectedNodeIds.delete(outputNodeId);
				nodesMap.get(outputNodeId)!.connectors.output.connectedNodeIds.delete(inputNodeId);
			},
			undo: () => {
				cordsMap.set(cordId, binnedCord);
				const inputNode = nodesMap.get(inputNodeId);
				const outputNode = nodesMap.get(outputNodeId);

				inputNode!.connectors.input.connectedNodeIds.add(outputNodeId);
				outputNode!.connectors.output.connectedNodeIds.add(inputNodeId);
			}
		});
	}

	let coordinates: CordCoordinates = $derived.by(() => {
		const outputNode = nodesMap.get(cordData.outputNodeId)!;
		const inputNode = nodesMap.get(cordData.inputNodeId)!;
		return {
			x1: outputNode.coordinates.x + OUTPUT_CONNECTOR_OFFSET.x,
			y1: outputNode.coordinates.y + OUTPUT_CONNECTOR_OFFSET.y,
			x2: inputNode.coordinates.x + INPUT_CONNECTOR_OFFSET.x,
			y2: inputNode.coordinates.y + INPUT_CONNECTOR_OFFSET.y
		};
	});
</script>

<Line isDraggedCord={false} {coordinates} {onClickRemove} {onDeleteBurst} {cordData} />
