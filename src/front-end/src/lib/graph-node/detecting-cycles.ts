import type { CyclicParams, CyclicResult } from '$lib/app';

/**
 * Checks if adding a connection would create a cycle in the graph
 * @param source - ID of the source node wanting to make a connection
 * @param target - ID of the target node to connect to
 * @param nodes - Map of nodes in the graph
 * @returns True if a cycle would be created, false otherwise
 */
function isCyclic({ source, target, nodes }: CyclicParams): boolean {
	const targetNode = nodes.get(target);
	if (source === target) {
		// connecting to oneself is a loop
		return true;
	}

	if (!targetNode || targetNode.connectors.output.connectedNodeIds.size === 0) {
		// if the target node has no output connections then it can't be cyclical
		return false;
	}

	const foobar = (nodeId: string): CyclicResult => {
		const visited = new Map<string, boolean>();
		const recStack = new Map<string, boolean>();

		for (const [nodeId] of nodes) {
			visited.set(nodeId, false);
			recStack.set(nodeId, false);
		}

		function isCyclicUtil(nodeId: string): boolean {
			if (!visited.get(nodeId)) {
				visited.set(nodeId, true);
				recStack.set(nodeId, true);

				const isNodeWantingAConnection = nodeId === source;

				if (isNodeWantingAConnection) {
					if (recStack.get(target)) {
						return true;
					}
				}

				const currentNode = nodes.get(nodeId);
				if (currentNode) {
					for (const [neighbourId] of currentNode.connectors.output.connectedNodeIds.entries()) {
						if (isCyclicUtil(neighbourId)) {
							return true;
						} else if (recStack.get(neighbourId)) {
							return true;
						}
					}
				}
			}

			recStack.set(nodeId, false);
			return false;
		}

		const fini = isCyclicUtil(nodeId);
		return {
			isCycle: fini,
			nodesVisited: visited
		};
	};

	function getHeadNodes(): string[] {
		const headNodes: string[] = [];
		for (const [nodeId, node] of nodes) {
			if (node.connectors.input.connectedNodeIds.size === 0) {
				headNodes.push(nodeId);
			}
		}
		return headNodes;
	}

	const headNodeIds = getHeadNodes();

	if (headNodeIds.length === 0) {
		throw new Error(
			'Invalid graph state: No head nodes found. A valid DAG must have at least one node without incoming edges.'
		);
	}

	for (const headNodeId of headNodeIds) {
		const cyclicAnswer = foobar(headNodeId);
		const isOurSubgraph = cyclicAnswer.nodesVisited.get(source) === true;
		if (isOurSubgraph) {
			return cyclicAnswer.isCycle;
		}
	}

	throw new Error("Shouldn't be here there's a mistake in the algorithm");
}

export { isCyclic };
