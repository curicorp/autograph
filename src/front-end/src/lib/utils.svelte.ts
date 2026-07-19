import type {
	GraphNode,
	NodesMap,
	PipelineStatus,
	CordMap,
	HistoryManager,
	BaseNodeHashMap,
	BackendFailure
} from '$lib/app';
import { createContext } from 'svelte';
import { EventType } from './enums';
import { SvelteSet } from 'svelte/reactivity';

export const [getNodesMapContext, setNodesMapContext] = createContext<() => NodesMap>();

export const [getCordsMapContext, setCordsMapContext] = createContext<() => CordMap>();

let pipelineStatus = $state({
	running: false,
	pipelineExecutionId: '',
	syncFailed: false
} as PipelineStatus);

export const getRunningPipelineState = () => pipelineStatus;

let failures = $state<BackendFailure>({
	count: 0,
	eventType: null,
	// TODO: At the moment I only leverage this for synchronise failures,
	// but we should just leverage this for all backend failure types to make it super clear
	// to the user what the problem in the backend is
	errorMessage: ''
});

export function backendFailures() {
	return {
		get count() {
			return failures.count;
		},
		set count(value: number) {
			failures.count = value;
		},
		get eventType() {
			return failures.eventType;
		},
		set eventType(value: EventType | null) {
			failures.eventType = value;
		},
		get errorMessage() {
			return failures.errorMessage;
		},
		set errorMessage(value: string) {
			failures.errorMessage = value;
		}
	};
}

export function deleteNodeFromGraph(
	nodeId: string,
	nodesMap: NodesMap,
	cordsMap: CordMap,
	historyManager: HistoryManager
) {
	const deletedNode = nodesMap.get(nodeId)!;
	const restoredConnections = {
		input: new Set(deletedNode!.connectors.input.connectedNodeIds),
		output: new Set(deletedNode!.connectors.output.connectedNodeIds)
	};
	const removedCords = Array.from(cordsMap.entries()).filter(
		([_, cord]) => cord.inputNodeId === nodeId || cord.outputNodeId === nodeId
	);

	historyManager.execute({
		call: () => {
			const inputConnector = deletedNode.connectors.input;
			const outputConnector = deletedNode.connectors.output;

			// Remove this node from all connected input nodes
			inputConnector.connectedNodeIds.forEach((connectedNodeId: string) => {
				const connectedNode = nodesMap.get(connectedNodeId);
				connectedNode?.connectors.output.connectedNodeIds.delete(deletedNode.id);
			});

			// Remove this node from all connected output nodes
			outputConnector.connectedNodeIds.forEach((connectedNodeId: string) => {
				const connectedNode = nodesMap.get(connectedNodeId);
				connectedNode?.connectors.input.connectedNodeIds.delete(deletedNode.id);
			});

			// Remove every cord that references this node, even if connector sets are stale.
			removedCords.forEach(([cordId]) => cordsMap.delete(cordId));

			// Keep the soft-deleted node internally consistent too.
			inputConnector.connectedNodeIds.clear();
			outputConnector.connectedNodeIds.clear();

			deletedNode.markedForDeletion = true;
		},
		undo: () => {
			// Put the node back and restore all connections
			nodesMap.set(deletedNode.id, deletedNode);
			restoredConnections.input.forEach((connectedNodeId) => {
				deletedNode.connectors.input.connectedNodeIds.add(connectedNodeId);
				nodesMap.get(connectedNodeId)?.connectors.output.connectedNodeIds.add(deletedNode.id);
			});
			restoredConnections.output.forEach((connectedNodeId) => {
				deletedNode.connectors.output.connectedNodeIds.add(connectedNodeId);
				nodesMap.get(connectedNodeId)?.connectors.input.connectedNodeIds.add(deletedNode.id);
			});
			removedCords.forEach(([cordId, cord]) => cordsMap.set(cordId, cord));

			deletedNode.markedForDeletion = false;
			// const url = new URL(page.url);
			// url.searchParams.set('nodeCommandDialogId', deletedNode.id);
			// goto(url, { replaceState: true });
			//
		}
	});
}

export const setRunningPipelineState = (status: PipelineStatus) => {
	pipelineStatus.running = status.running;
	pipelineStatus.pipelineExecutionId = status.pipelineExecutionId;
};

export function getNodeFromNodeMap(nodesMap: NodesMap, nodeId: string): GraphNode {
	const node = nodesMap.get(nodeId);
	if (!node) {
		throw new Error(`Node store not found for node id: ${nodeId}`);
	}
	return node;
}

export function getNodeFromNodeMapContext(nodeId: string): GraphNode {
	const nodesMap = getNodesMapContext()();
	const node = nodesMap.get(nodeId);
	if (!node) {
		throw new Error(`Node store not found for node id: ${nodeId}`);
	}
	return node;
}
