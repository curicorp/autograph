import type {
	BaseNodeHashMap,
	GraphNode,
	BuildsHashMap,
	BuildGraphHashMap,
	NodesMap,
	CordMap
} from '$lib/app';
import { ConnectorType, EventType } from '$lib/enums';
import { SvelteMap, SvelteSet } from 'svelte/reactivity';
import { createCordId, getConnectorId } from './helpers';

export function setupGraphStateMaps(
	graphId: string,
	rawNodes: BaseNodeHashMap,
	nodesMap: NodesMap,
	cordsMap: CordMap
) {
	if (nodesMap.size > 0) {
		nodesMap.clear();
	}
	if (cordsMap.size > 0) {
		cordsMap.clear();
	}

	for (const [_, node] of Object.entries(rawNodes)) {
		let buildsHashMap: BuildsHashMap = new SvelteMap();
		if (node.latestBuild) {
			buildsHashMap.set(node.latestBuild.id, node.latestBuild);
		}

		const graphNode: GraphNode = {
			id: node.id,
			markedForDeletion: false,
			coordinates: node.coordinates,
			command: node.command,
			builds: buildsHashMap,
			name: node.name,
			gitSettings: node.gitSettings,
			failed: false,
			running: false,
			connectors: {
				input: {
					id: getConnectorId(ConnectorType.Input, node.id),
					connectedNodeIds: new SvelteSet(node.connections.input)
				},
				output: {
					id: getConnectorId(ConnectorType.Output, node.id),
					connectedNodeIds: new SvelteSet(node.connections.output)
				}
			}
		};

		const latestStatus = Array.from(graphNode.builds.values()).at(-1)?.status;

		const failed =
			!!latestStatus &&
			[
				EventType.NodeCompletedFailed,
				EventType.NodeCompletedFailedContainerCouldNotStart,
				EventType.NodeCompletedInternalServerError,
				EventType.NodeDependencyFailed
			].includes(latestStatus);

		const running =
			!!latestStatus && [EventType.NodeRunning, EventType.NodeStarted].includes(latestStatus);

		graphNode.running = running;

		graphNode.failed = failed;

		const reactiveNode = $state(graphNode);

		nodesMap.set(node.id, reactiveNode);

		for (const connectionId of node.connections.input) {
			const cordId = createCordId(connectionId, node.id);
			cordsMap.set(cordId, {
				inputNodeId: node.id,
				outputNodeId: connectionId,
				animationCount: -1
			});
		}

		for (const connectionId of node.connections.output) {
			const cordId = createCordId(node.id, connectionId);
			cordsMap.set(cordId, {
				inputNodeId: connectionId,
				outputNodeId: node.id,
				animationCount: -1
			});
		}
	}

	return {
		nodesMap,
		cordsMap
	};
}
