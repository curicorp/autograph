import { describe, it } from 'node:test';
import { setupNodesMap as sut } from './setup-graph-nodes.svelte';
import assert from 'node:assert/strict';
import type { BaseNodeHashMap, GraphNode, GraphNodeHashMap } from '$lib/app';
import type { ComponentType } from 'svelte';

const MockComponent = {} as ComponentType;

const testGraph: BaseNodeHashMap = {
	node1: {
		id: 'node1',
		command: "echo 'Starting node 1'",
		connections: {
			input: [], // Empty array as this is a starting node
			output: ['node3', 'node4']
		},
		coordinates: { x: 100, y: 100 }
	},
	node2: {
		id: 'node2',
		command: "echo 'Starting node 2'",
		connections: {
			input: [], // Empty array as this is a starting node
			output: ['node3', 'node5']
		},
		coordinates: { x: 300, y: 100 }
	},
	node3: {
		id: 'node3',
		command: "echo 'Processing middle node'",
		connections: {
			input: ['node1', 'node2'], // Connected to both starting nodes
			output: []
		},
		coordinates: { x: 200, y: 200 }
	},
	node4: {
		id: 'node4',
		command: "echo 'Processing branch from node1'",
		connections: {
			input: ['node1'],
			output: []
		},
		coordinates: { x: 100, y: 300 }
	},
	node5: {
		id: 'node5',
		command: "echo 'Processing branch from node2'",
		connections: {
			input: ['node2'],
			output: []
		},
		coordinates: { x: 300, y: 300 }
	}
};

const expectedOutput: GraphNodeHashMap = new Map([
	[
		'node1',
		{
			id: 'node1',
			command: "echo 'Starting node 1'",
			connectors: {
				input: {
					connectedNodeIds: new Set(),
					id: 'input-connector-node1'
				},
				output: {
					connectedNodeIds: new Set(['node3', 'node4']),
					id: 'output-connector-node1'
				}
			},
			builds: new Map(),
			Component: MockComponent,
			coordinates: { x: 100, y: 100 }
		}
	],
	[
		'node2',
		{
			id: 'node2',
			command: "echo 'Starting node 2'",
			connectors: {
				input: {
					connectedNodeIds: new Set(),
					id: 'input-connector-node2'
				},
				output: {
					connectedNodeIds: new Set(['node3', 'node5']),
					id: 'output-connector-node2'
				}
			},
			builds: new Map(),
			Component: MockComponent,
			coordinates: { x: 300, y: 100 }
		}
	],
	[
		'node3',
		{
			id: 'node3',
			command: "echo 'Processing middle node'",
			connectors: {
				input: {
					connectedNodeIds: new Set(['node1', 'node2']),
					id: 'input-connector-node3'
				},
				output: {
					connectedNodeIds: new Set(),
					id: 'output-connector-node3'
				}
			},
			builds: new Map(),
			Component: MockComponent,
			coordinates: { x: 200, y: 200 }
		}
	],
	[
		'node4',
		{
			id: 'node4',
			command: "echo 'Processing branch from node1'",
			connectors: {
				input: {
					connectedNodeIds: new Set(['node1']),
					id: 'input-connector-node4'
				},
				output: {
					connectedNodeIds: new Set(),
					id: 'output-connector-node4'
				}
			},
			builds: new Map(),
			Component: MockComponent,
			coordinates: { x: 100, y: 300 }
		}
	],
	[
		'node5',
		{
			id: 'node5',
			command: "echo 'Processing branch from node2'",
			connectors: {
				input: {
					connectedNodeIds: new Set(['node2']),
					id: 'input-connector-node5'
				},
				output: {
					connectedNodeIds: new Set(),
					id: 'output-connector-node5'
				}
			},
			builds: new Map(),
			Component: MockComponent,
			coordinates: { x: 300, y: 300 }
		}
	]
]);

describe('connect dag', () => {
	it('should construct a valid DAG', () => {
		const output = sut(testGraph, MockComponent);
		for (const [nodeId, actualNode] of output.entries()) {
			assert.strictEqual(
				expectedOutput.has(nodeId),
				true,
				`Expected output should contain node ${nodeId}`
			);
			const expectedNode = expectedOutput.get(nodeId)!;

			// Assert individual fields
			assert.strictEqual(actualNode.id, expectedNode.id, `Node ${nodeId}: id should match`);
			assert.strictEqual(
				actualNode.command,
				expectedNode.command,
				`Node ${nodeId}: command should match`
			);
			assert.strictEqual(
				actualNode.Component,
				expectedNode.Component,
				`Node ${nodeId}: Component should match`
			);
			assert.deepStrictEqual(
				actualNode.coordinates,
				expectedNode.coordinates,
				`Node ${nodeId}: coordinates should match`
			);

			// Check builds map
			assert.strictEqual(
				actualNode.builds.size,
				expectedNode.builds.size,
				`Node ${nodeId}: builds map size should match`
			);

			// Check connectors
			assert.strictEqual(
				actualNode.connectors.input.id,
				expectedNode.connectors.input.id,
				`Node ${nodeId}: input connector id should match`
			);
			assert.strictEqual(
				actualNode.connectors.output.id,
				expectedNode.connectors.output.id,
				`Node ${nodeId}: output connector id should match`
			);

			// Check connector sets - convert to arrays for comparison
			const actualInputNodes = Array.from(actualNode.connectors.input.connectedNodeIds).sort();
			const expectedInputNodes = Array.from(expectedNode.connectors.input.connectedNodeIds).sort();
			assert.deepStrictEqual(
				actualInputNodes,
				expectedInputNodes,
				`Node ${nodeId}: input connections should match`
			);

			const actualOutputNodes = Array.from(actualNode.connectors.output.connectedNodeIds).sort();
			const expectedOutputNodes = Array.from(
				expectedNode.connectors.output.connectedNodeIds
			).sort();
			assert.deepStrictEqual(
				actualOutputNodes,
				expectedOutputNodes,
				`Node ${nodeId}: output connections should match`
			);
		}
	});
});
