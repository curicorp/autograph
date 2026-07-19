import { describe, it } from 'node:test';
import assert from 'node:assert';
import type { GraphNode } from '$lib/app';
import { identifyHeadNodes } from './identify-head-nodes';
import { createTestNode } from './helpers';

describe('identify head of the graph', () => {
	it('chooses the node that has no input connections', () => {
		let nodes: Map<string, GraphNode>;
		let nodeA: GraphNode;
		let nodeB: GraphNode;
		let nodeC: GraphNode;

		// A → B → C
		nodeA = createTestNode('A');
		nodeB = createTestNode('B');
		nodeC = createTestNode('C');

		nodes = new Map([
			['A', nodeA],
			['B', nodeB],
			['C', nodeC]
		]);

		nodeA.connectors.output.connectedNodeIds.add('B');
		nodeB.connectors.input.connectedNodeIds.add('A');
		nodeB.connectors.output.connectedNodeIds.add('C');
		nodeC.connectors.input.connectedNodeIds.add('B');

		const result = identifyHeadNodes(nodes);

		assert.deepStrictEqual(result, new Map([['A', nodeA]]));
	});

	it("returns multiple head nodes if there are N subgraphs i.e. it's not a single connected graph", () => {
		// Subgraph 1:    Subgraph 2:
		// A → B          D → E
		// ↓              ↓
		// C              F
		const nodeA = createTestNode('A');
		const nodeB = createTestNode('B');
		const nodeC = createTestNode('C');
		const nodeD = createTestNode('D');
		const nodeE = createTestNode('E');
		const nodeF = createTestNode('F');

		// Set up first subgraph
		nodeA.connectors.output.connectedNodeIds.add('B');
		nodeB.connectors.input.connectedNodeIds.add('A');
		nodeA.connectors.output.connectedNodeIds.add('C');
		nodeC.connectors.input.connectedNodeIds.add('A');

		// Set up second subgraph
		nodeD.connectors.output.connectedNodeIds.add('E');
		nodeE.connectors.input.connectedNodeIds.add('D');
		nodeD.connectors.output.connectedNodeIds.add('F');
		nodeF.connectors.input.connectedNodeIds.add('D');

		const nodes = new Map([
			['A', nodeA],
			['B', nodeB],
			['C', nodeC],
			['D', nodeD],
			['E', nodeE],
			['F', nodeF]
		]);

		const result = identifyHeadNodes(nodes);

		assert.deepStrictEqual(
			result,
			new Map([
				['A', nodeA],
				['D', nodeD]
			])
		);
	});
});
