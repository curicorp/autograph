import type { GraphNode } from '$lib/app';
import { ConnectorType } from '$lib/enums';
import { SvelteMap, SvelteSet } from 'svelte/reactivity';

export function getNodeElementId(nodeId: string): string {
	return `node-${nodeId}`;
}

export function getInputConnectorElementId(nodeId: string): string {
	return `input-connector-${nodeId}`;
}

export function getOutputConnectorElementId(nodeId: string): string {
	return `output-connector-${nodeId}`;
}

export function getConnectorId(type: ConnectorType, id: string): string {
	return `${type}-connector-${id}`;
}

export const createCordId = (outputNodeId: string, inputNodeId: string): string =>
	`cord-${outputNodeId}-${inputNodeId}`;

export function createTestNode(id: string): GraphNode {
	return {
		id,
		name: '',
		markedForDeletion: false,
		builds: new SvelteMap(),
		command: null,
		coordinates: { x: 0, y: 0 },
		connectors: {
			input: {
				id: id + '_input',
				connectedNodeIds: new SvelteSet()
			},
			output: {
				id: id + '_output',
				connectedNodeIds: new SvelteSet()
			}
		}
	};
}
