import type { GraphNode } from '$lib/app';

/**
 * Identifies the head nodes in the provided graph.
 * @param nodes - Map of nodes in the graph.
 * @returns Map of head nodes.
 */
export function identifyHeadNodes(nodes: Map<string, GraphNode>): Map<string, GraphNode> {
	const headNodes = new Map<string, GraphNode>();

	for (const [nodeId, node] of nodes) {
		if (node.connectors.input.connectedNodeIds.size === 0) {
			headNodes.set(nodeId, node);
		}
	}

	return headNodes;
}
