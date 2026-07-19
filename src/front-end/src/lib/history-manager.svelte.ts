import { createContext } from 'svelte';
import type { Command, CordMap, HistoryManager, NodesMap } from './app';
import { saveNodes } from './api.svelte';
import { createCordId } from './graph-node/helpers';
import { backendFailures } from './utils.svelte';
import { page } from '$app/state';

async function saveGraphNoGitConfigWithFailureCounter(graphName: string, nodesMap: NodesMap) {
	try {
		await saveNodes(page.params.graphId!, graphName, nodesMap);
	} catch {
		backendFailures().count += 1;
	}
}

// linear history stack
export function createHistoryManager(
	graphName: string,
	nodesMap: NodesMap,
	cordsMap: CordMap
): HistoryManager {
	let undoStack: Command[] = [];
	let redoStack: Command[] = [];

	function validateGraphState(operation: string) {
		const errors: string[] = [];

		for (const [cordId, cord] of cordsMap) {
			const outputNode = nodesMap.get(cord.outputNodeId);
			if (!outputNode) {
				errors.push(`cord ${cordId} references missing output node ${cord.outputNodeId}`);
			}

			const inputNode = nodesMap.get(cord.inputNodeId);
			if (!inputNode) {
				errors.push(`cord ${cordId} references missing input node ${cord.inputNodeId}`);
			}

			if (outputNode && !outputNode.connectors.output.connectedNodeIds.has(cord.inputNodeId)) {
				errors.push(
					`cord ${cordId} exists but output node ${cord.outputNodeId} is missing connectedNodeId ${cord.inputNodeId}`
				);
			}

			if (inputNode && !inputNode.connectors.input.connectedNodeIds.has(cord.outputNodeId)) {
				errors.push(
					`cord ${cordId} exists but input node ${cord.inputNodeId} is missing connectedNodeId ${cord.outputNodeId}`
				);
			}

			const expectedCordId = createCordId(cord.outputNodeId, cord.inputNodeId);
			if (expectedCordId !== cordId) {
				errors.push(
					`cord ${cordId} has mismatched endpoints; expected id ${expectedCordId} for ${cord.outputNodeId} -> ${cord.inputNodeId}`
				);
			}
		}

		for (const [nodeId, node] of nodesMap) {
			for (const connectedNodeId of node.connectors.output.connectedNodeIds) {
				const connectedNode = nodesMap.get(connectedNodeId);
				if (!connectedNode) {
					errors.push(`node ${nodeId} output references missing node ${connectedNodeId}`);
					continue;
				}

				const cordId = createCordId(nodeId, connectedNodeId);
				if (!cordsMap.has(cordId)) {
					errors.push(
						`node ${nodeId} output references ${connectedNodeId} but cord ${cordId} does not exist`
					);
				}

				if (!connectedNode.connectors.input.connectedNodeIds.has(nodeId)) {
					errors.push(
						`node ${nodeId} output references ${connectedNodeId} but input node ${connectedNodeId} is missing ${nodeId}`
					);
				}
			}

			for (const connectedNodeId of node.connectors.input.connectedNodeIds) {
				const connectedNode = nodesMap.get(connectedNodeId);
				if (!connectedNode) {
					errors.push(`node ${nodeId} input references missing node ${connectedNodeId}`);
					continue;
				}

				const cordId = createCordId(connectedNodeId, nodeId);
				if (!cordsMap.has(cordId)) {
					errors.push(
						`node ${nodeId} input references ${connectedNodeId} but cord ${cordId} does not exist`
					);
				}

				if (!connectedNode.connectors.output.connectedNodeIds.has(nodeId)) {
					errors.push(
						`node ${nodeId} input references ${connectedNodeId} but output node ${connectedNodeId} is missing ${nodeId}`
					);
				}
			}
		}

		if (errors.length === 0) {
			return;
		}

		const summary = [
			`Graph state validation failed after ${operation}.`,
			`nodesMap size: ${nodesMap.size}`,
			`cordsMap size: ${cordsMap.size}`,
			`undoStack size: ${undoStack.length}`,
			`redoStack size: ${redoStack.length}`,
			...errors.map((error, index) => `${index + 1}. ${error}`)
		].join('\n');

		console.error(summary, {
			operation,
			errors,
			nodesMap,
			cordsMap,
			undoStack,
			redoStack
		});
		console.trace(`Graph validation stack trace for ${operation}`);
		alert(summary);
	}

	return {
		execute: (command: Command) => {
			command.call();
			undoStack.push(command);
			redoStack = [];
			validateGraphState('execute');
			saveGraphNoGitConfigWithFailureCounter(graphName, nodesMap);
		},
		record: (command: Command) => {
			// this is for things that have happened, but we just wish to record
			// that way we can still undo them
			undoStack.push(command);
			redoStack = [];
			validateGraphState('record');
			saveGraphNoGitConfigWithFailureCounter(graphName, nodesMap);
		},
		undo: () => {
			const command = undoStack.pop();
			if (!command) {
				return;
			}
			command.undo();
			redoStack.push(command);
			validateGraphState('undo');
			saveGraphNoGitConfigWithFailureCounter(graphName, nodesMap);
		},
		redo: () => {
			const command = redoStack.pop();
			if (!command) {
				return;
			}
			command.call();
			undoStack.push(command);

			validateGraphState('redo');
			saveGraphNoGitConfigWithFailureCounter(graphName, nodesMap);
		}
	};
}

export const [getHistoryManagerFromContext, setHistoryManagerFromContext] =
	createContext<HistoryManager>();
