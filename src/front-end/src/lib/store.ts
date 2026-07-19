import type { NodesMap, EventResponse, MouseGraph, Cord } from '$lib/app';
import { writable, derived } from 'svelte/store';
export const scalingFactorStore = writable<Number>(1);
export const messageStore = writable<EventResponse | null>(null);
export const currentOutputConnectorStore = writable<HTMLElement | null>(null);
export const currentInputConnectorStore = writable<HTMLElement | null>(null);
export const currentSelectedNodeStore = writable<HTMLElement | null>(null);
export const commitStore = writable<string | null>('HEAD');

// Combine the separate stores into a single read-only store
export const globalState = derived(
	[
		scalingFactorStore,
		currentOutputConnectorStore,
		currentInputConnectorStore,
		currentSelectedNodeStore,
		commitStore
	],
	([
		scalingFactor,
		currentOutputConnector,
		currentInputConnector,
		currentSelectedNode,
		currentCommit
	]) => ({
		scalingFactor,
		currentOutputConnector,
		currentInputConnector,
		currentSelectedNode,
		currentCommit
	})
);
