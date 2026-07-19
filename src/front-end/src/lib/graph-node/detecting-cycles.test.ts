import assert from 'node:assert/strict';
import { describe, it, before, beforeEach } from 'node:test';
import { isCyclic } from './detecting-cycles';
import { createTestNode } from './helpers';
import type { GraphNode } from '$lib/app';

describe('Graph Cycle Detection', () => {
	describe('Simple Path', () => {
		let nodes: Map<string, GraphNode>;
		let nodeA: GraphNode;
		let nodeB: GraphNode;
		let nodeC: GraphNode;

		beforeEach(() => {
			// A → B → C
			nodeA = createTestNode('A');
			nodeB = createTestNode('B');
			nodeC = createTestNode('C');

			nodes = new Map([
				['A', nodeA],
				['B', nodeB],
				['C', nodeC]
			]);
		});

		it('should detect cycle when connecting end to start (C → A)', () => {
			nodeA.connectors.output.connectedNodeIds.add('B');
			nodeB.connectors.input.connectedNodeIds.add('A');
			nodeB.connectors.output.connectedNodeIds.add('C');
			nodeC.connectors.input.connectedNodeIds.add('B');
			assert.equal(isCyclic({ source: 'C', target: 'A', nodes }), true);
		});

		it('should not detect cycle when connecting in forward direction (A → C)', () => {
			nodeA.connectors.output.connectedNodeIds.add('B');
			nodeB.connectors.input.connectedNodeIds.add('A');
			assert.equal(isCyclic({ source: 'A', target: 'C', nodes }), false);
		});
	});

	describe('Branching Paths', () => {
		let nodes: Map<string, GraphNode>;
		let nodeA: GraphNode;
		let nodeB: GraphNode;
		let nodeC: GraphNode;

		beforeEach(() => {
			// A → B
			// ↓
			// C
			nodeA = createTestNode('A');
			nodeB = createTestNode('B');
			nodeC = createTestNode('C');

			nodes = new Map([
				['A', nodeA],
				['B', nodeB],
				['C', nodeC]
			]);

			// Set up initial connections
			nodeA.connectors.output.connectedNodeIds.add('B');
			nodeB.connectors.input.connectedNodeIds.add('A');
			nodeA.connectors.output.connectedNodeIds.add('C');
			nodeC.connectors.input.connectedNodeIds.add('A');
		});

		it('should detect cycle when connecting B → A', () => {
			assert.equal(isCyclic({ source: 'B', target: 'A', nodes }), true);
		});

		it('should not detect cycle when connecting B → C', () => {
			assert.equal(isCyclic({ source: 'B', target: 'C', nodes }), false);
		});
	});

	describe('Diamond Shape', () => {
		let nodes: Map<string, GraphNode>;

		before(() => {
			//     A
			//   /   \
			//  B     C
			//   \   /
			//     D
			const nodeA = createTestNode('A');
			const nodeB = createTestNode('B');
			const nodeC = createTestNode('C');
			const nodeD = createTestNode('D');

			nodeA.connectors.output.connectedNodeIds.add('B');
			nodeB.connectors.input.connectedNodeIds.add('A');
			nodeA.connectors.output.connectedNodeIds.add('C');
			nodeC.connectors.input.connectedNodeIds.add('A');
			nodeB.connectors.output.connectedNodeIds.add('D');
			nodeD.connectors.input.connectedNodeIds.add('B');
			nodeC.connectors.output.connectedNodeIds.add('D');
			nodeD.connectors.input.connectedNodeIds.add('C');

			nodes = new Map([
				['A', nodeA],
				['B', nodeB],
				['C', nodeC],
				['D', nodeD]
			]);
		});

		it('should detect cycle when connecting bottom to top (D → A)', () => {
			assert.equal(isCyclic({ source: 'D', target: 'A', nodes }), true);
		});

		it('should not detect cycle when connecting across (B → C)', () => {
			assert.equal(isCyclic({ source: 'B', target: 'C', nodes }), false);
		});
	});

	describe('Self Loop', () => {
		let nodes: Map<string, GraphNode>;

		before(() => {
			const nodeA = createTestNode('A');
			nodes = new Map([['A', nodeA]]);
		});

		it('should detect cycle when attempting self-connection', () => {
			assert.equal(isCyclic({ source: 'A', target: 'A', nodes }), true);
		});
	});

	describe('Joining Separate Subgraphs', () => {
		let nodes: Map<string, GraphNode>;

		before(() => {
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

			nodes = new Map([
				['A', nodeA],
				['B', nodeB],
				['C', nodeC],
				['D', nodeD],
				['E', nodeE],
				['F', nodeF]
			]);
		});

		it('should not detect cycle when connecting separate subgraphs (C → D)', () => {
			assert.equal(isCyclic({ source: 'C', target: 'D', nodes }), false);
		});

		it('should not detect cycle when connecting subgraphs (F → A)', () => {
			assert.equal(isCyclic({ source: 'F', target: 'A', nodes }), false);
		});

		it('should not detect cycle when connecting across subgraphs (B → F)', () => {
			assert.equal(isCyclic({ source: 'B', target: 'F', nodes }), false);
		});

		it('should detect a cycle when connecting inside of a subgraphs (C → A)', () => {
			assert.equal(isCyclic({ source: 'C', target: 'A', nodes }), true);
		});
	});

	describe('A loop within a subgraph', () => {
		let nodes: Map<string, GraphNode>;

		before(() => {
			const nodeA = createTestNode('A');
			const nodeB = createTestNode('B');
			const nodeC = createTestNode('C');
			const nodeD = createTestNode('D');
			const nodeE = createTestNode('E');
			const nodeF = createTestNode('F');

			// Set up first graph with no loop
			nodeA.connectors.output.connectedNodeIds.add('B');
			nodeB.connectors.input.connectedNodeIds.add('A');
			nodeA.connectors.output.connectedNodeIds.add('C');
			nodeC.connectors.input.connectedNodeIds.add('A');

			// Set up second subgraph that we'll create a loop in
			nodeD.connectors.output.connectedNodeIds.add('E');
			nodeE.connectors.input.connectedNodeIds.add('D');
			nodeD.connectors.output.connectedNodeIds.add('F');
			nodeF.connectors.input.connectedNodeIds.add('D');

			nodes = new Map([
				['A', nodeA],
				['B', nodeB],
				['C', nodeC],
				['D', nodeD],
				['E', nodeE],
				['F', nodeF]
			]);
		});

		it("correctly detects there's a cycle in a subgraph when the other graph does not have a cycle", () => {
			assert.equal(isCyclic({ source: 'F', target: 'D', nodes }), true);
		});
	});

	describe('Complex Graph', () => {
		let nodes: Map<string, GraphNode>;
		let nodeA: GraphNode;
		let nodeB: GraphNode;
		let nodeC: GraphNode;
		let nodeD: GraphNode;
		let nodeE: GraphNode;
		let nodeF: GraphNode;

		beforeEach(() => {
			// A → B → C → E
			//     \  ^   ^
			//      \ |   |
			//       D → F
			nodeA = createTestNode('A');
			nodeB = createTestNode('B');
			nodeC = createTestNode('C');
			nodeD = createTestNode('D');
			nodeE = createTestNode('E');
			nodeF = createTestNode('F');

			nodes = new Map([
				['A', nodeA],
				['B', nodeB],
				['C', nodeC],
				['D', nodeD],
				['E', nodeE],
				['F', nodeF]
			]);

			// Set up initial connections
			nodeA.connectors.output.connectedNodeIds.add('B');
			nodeB.connectors.input.connectedNodeIds.add('A');

			nodeB.connectors.output.connectedNodeIds.add('C');
			nodeC.connectors.input.connectedNodeIds.add('B');

			nodeB.connectors.output.connectedNodeIds.add('D');
			nodeD.connectors.input.connectedNodeIds.add('B');

			nodeC.connectors.output.connectedNodeIds.add('E');
			nodeE.connectors.input.connectedNodeIds.add('C');

			nodeD.connectors.output.connectedNodeIds.add('C');
			nodeC.connectors.input.connectedNodeIds.add('D');

			nodeD.connectors.output.connectedNodeIds.add('F');
			nodeF.connectors.input.connectedNodeIds.add('D');

			nodeF.connectors.output.connectedNodeIds.add('E');
			nodeE.connectors.input.connectedNodeIds.add('F');
		});

		it('should not detect cycle when connecting D to C', () => {
			assert.equal(isCyclic({ source: 'D', target: 'C', nodes }), false);
		});

		it('should not detect cycle when connecting F to E', () => {
			assert.equal(isCyclic({ source: 'F', target: 'E', nodes }), false);
		});
	});
});
